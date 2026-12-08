package migrations

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"cloud-conference-backend/internal/service"
	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

func TestMeetingSchemaAndEndEvents(t *testing.T) {
	ctx := context.Background()
	node := gdb.ConfigNode{Type: "sqlite", Link: fmt.Sprintf("sqlite::@file(%s)", filepath.Join(t.TempDir(), "history.db"))}
	if err := gdb.SetConfigGroup(gdb.DefaultGroupName, gdb.ConfigGroup{node}); err != nil {
		t.Fatal(err)
	}
	db := g.DB()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	exec("CREATE TABLE meeting_appointment (ID INTEGER PRIMARY KEY, STATUS TEXT, END_REASON TEXT, CREATOR_ID INTEGER DEFAULT 0, UPDATED_AT TIMESTAMP, DELETED_AT TIMESTAMP)")
	exec("INSERT INTO meeting_appointment(ID,STATUS,UPDATED_AT) VALUES(1,'running',NULL),(2,'running',NULL),(3,'cancelled',NULL),(4,'ended','2021-09-01 12:00:00'),(5,'running',NULL)")
	must(UpgradeMeetingSchema(ctx, db))
	exec("INSERT INTO class_course(TITLE,TEACHER_ID) VALUES('migration check',7)")
	exec("INSERT INTO user_contact(OWNER_ID,CONTACT_ID,REMARK) VALUES(1,2,'private')")
	must(UpgradeMeetingSchema(ctx, db))
	classCount, err := db.GetValue(ctx, "SELECT count(*) FROM class_course WHERE TEACHER_ID=7")
	must(err)
	if classCount.Int() != 1 {
		t.Fatal("重复升级没有保留课堂数据")
	}
	exec("CREATE TABLE meeting_attendance(APPOINTMENT_ID INTEGER, USER_ID INTEGER)")
	exec("UPDATE meeting_appointment SET CREATOR_ID=6 WHERE ID=1")
	exec("INSERT INTO meeting_attendance VALUES(1,7),(2,8)")
	for user, want := range map[int64]bool{6: true, 7: true, 8: false} {
		got, err := service.CanAccessFollowups(ctx, 1, user)
		must(err)
		if got != want {
			t.Fatalf("followup visibility for %d: got %v", user, got)
		}
	}
	exec("INSERT INTO chat_file(MEETING_ID, USER_ID, NAME, MIME, KIND, DATA) VALUES(1,7,'agenda.txt','text/plain','file',X'6162')")
	item := service.FollowupItem{Id: "one", Kind: "todo", Matter: "确认议程"}
	must(service.SyncFollowups(ctx, 1, []service.FollowupItem{item}))
	must(service.SetFollowupDone(ctx, 1, item.Id, true))
	must(UpgradeMeetingSchema(ctx, db))
	item.Matter = "复核议程"
	must(service.SyncFollowups(ctx, 1, []service.FollowupItem{item}))
	rows, err := service.ListFollowups(ctx, 1)
	must(err)
	if len(rows) != 1 || !rows[0].Done || rows[0].Matter != item.Matter {
		t.Fatal("followup state lost on migration or resync")
	}
	v, err := db.GetValue(ctx, "SELECT REMARK FROM user_contact WHERE OWNER_ID=1 AND CONTACT_ID=2")
	must(err)
	if v.String() != "private" {
		t.Fatal("migration changed existing contact")
	}
	meetings := service.NewMeetingService(nil)
	const stopped = int64(1795862712)
	must(meetings.SyncUpstreamStatus(ctx, 1, "empty_timeout", stopped))
	must(meetings.ConfirmHostEnd(ctx, 1))
	meetings.MarkRunning(ctx, 1)
	must(meetings.SyncUpstreamStatus(ctx, 1, "ended", stopped+300))
	exec("UPDATE meeting_appointment SET UPDATED_AT='2030-01-01' WHERE ID=1")
	row, err := meetings.GetDetail(ctx, 1)
	must(err)
	if row.EndedAt == nil || row.EndedAt.Timestamp() != stopped || row.EndReason != "empty_timeout" || row.Status != "ended" {
		t.Fatal("late notification changed the original stop event")
	}
	must(meetings.SyncUpstreamStatus(ctx, 2, "ended", 0))
	row, err = meetings.GetDetail(ctx, 2)
	must(err)
	if row.EndedAt != nil {
		t.Fatal("reconciliation invented a time")
	}
	must(meetings.SyncUpstreamStatus(ctx, 2, "ended", stopped))
	row, err = meetings.GetDetail(ctx, 2)
	must(err)
	if row.EndedAt == nil || row.EndedAt.Timestamp() != stopped {
		t.Fatal("late stop event was lost")
	}
	must(meetings.SyncUpstreamStatus(ctx, 3, "ended", stopped))
	must(meetings.SyncUpstreamStatus(ctx, 5, "failed", stopped))
	for _, id := range []int64{3, 4, 5} {
		row, err = meetings.GetDetail(ctx, id)
		must(err)
		if row.EndedAt != nil {
			t.Fatalf("unexpected end time on row %d", id)
		}
	}
}
