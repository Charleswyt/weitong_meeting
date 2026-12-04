package service

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
)

type FollowupItem struct {
	Id       string
	Kind     string
	Owner    string
	Matter   string
	Due      string
	Done     bool
	RemindAt string
}

const followupTable = "meeting_followup"

// 主持人和实际参加过本场的人可以协作处理会后事项。
const followupAudience = `(m.creator_id = ? OR EXISTS (
 SELECT 1 FROM meeting_attendance a WHERE a.appointment_id = m.id AND a.user_id = ?
))`

func CanAccessFollowups(ctx context.Context, appointmentId, userId int64) (bool, error) {
	if userId <= 0 {
		return false, nil
	}
	v, err := g.DB().GetValue(ctx, `SELECT COUNT(*) FROM meeting_appointment m
WHERE m.id = ? AND m.deleted_at IS NULL AND `+followupAudience, appointmentId, userId, userId)
	if err != nil {
		return false, err
	}
	return v.Int() > 0, nil
}

func SyncFollowups(ctx context.Context, appointmentId int64, items []FollowupItem) error {
	if appointmentId == 0 {
		return nil
	}
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		now := gtime.Now()
		for _, it := range items {
			id := strings.TrimSpace(it.Id)
			matter := trimFollow(it.Matter, 200)
			if id == "" || utf8.RuneCountInString(id) > 64 || matter == "" || (it.Kind != "resolution" && it.Kind != "todo") {
				continue
			}
			// 两端可以同时同步同一份纪要，已完成标记和提醒由各自的操作更新。
			_, err := tx.Exec(`INSERT INTO meeting_followup
 (appointment_id, id, kind, owner_name, matter, due_text, created_at, updated_at)
 VALUES (?, ?, ?, ?, ?, ?, ?, ?)
 ON CONFLICT(appointment_id, id) DO UPDATE SET kind=excluded.kind, owner_name=excluded.owner_name,
 matter=excluded.matter, due_text=excluded.due_text, updated_at=excluded.updated_at`,
				appointmentId, id, it.Kind, trimFollow(it.Owner, 40), matter, trimFollow(it.Due, 64), now, now)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func ListFollowups(ctx context.Context, appointmentId int64) ([]FollowupItem, error) {
	type row struct {
		Id       string      `json:"id"`
		Kind     string      `json:"kind"`
		Owner    string      `json:"owner_name"`
		Matter   string      `json:"matter"`
		Due      string      `json:"due_text"`
		Done     int         `json:"done"`
		RemindAt *gtime.Time `json:"remind_at"`
	}
	var rows []row
	err := g.DB().Model(followupTable).Ctx(ctx).
		Where("appointment_id", appointmentId).
		OrderAsc("created_at").
		OrderAsc("id").
		Scan(&rows)
	if err != nil {
		return nil, err
	}
	out := make([]FollowupItem, 0, len(rows))
	for _, r := range rows {
		item := FollowupItem{
			Id: r.Id, Kind: r.Kind, Owner: r.Owner, Matter: r.Matter, Due: r.Due, Done: r.Done == 1,
		}
		if r.RemindAt != nil {
			item.RemindAt = r.RemindAt.Format("Y-m-d\\TH:i:sP")
		}
		out = append(out, item)
	}
	return out, nil
}

func SetFollowupDone(ctx context.Context, appointmentId int64, followupId string, done bool) error {
	v := 0
	if done {
		v = 1
	}
	_, err := g.DB().Model(followupTable).Ctx(ctx).
		Where("appointment_id", appointmentId).
		Where("id", followupId).
		Data(g.Map{"done": v, "updated_at": gtime.Now()}).
		Update()
	return err
}

func SetFollowupRemind(ctx context.Context, appointmentId int64, followupId, remindAt string) error {
	data := g.Map{"updated_at": gtime.Now()}
	remindAt = strings.TrimSpace(remindAt)
	if remindAt == "" {
		data["remind_at"] = nil
	} else {
		t, err := gtime.StrToTime(remindAt)
		if err != nil {
			return err
		}
		data["remind_at"] = t
	}
	_, err := g.DB().Model(followupTable).Ctx(ctx).
		Where("appointment_id", appointmentId).
		Where("id", followupId).
		Data(data).
		Update()
	return err
}

type DueFollowup struct {
	FollowupItem
	MeetingId int64
	Title     string
}

func DueFollowups(ctx context.Context, userId int64) ([]DueFollowup, error) {
	if userId == 0 {
		return nil, nil
	}
	type row struct {
		Id            string      `json:"id"`
		AppointmentId int64       `json:"appointment_id"`
		Kind          string      `json:"kind"`
		Owner         string      `json:"owner_name"`
		Matter        string      `json:"matter"`
		Due           string      `json:"due_text"`
		RemindAt      *gtime.Time `json:"remind_at"`
		Title         string      `json:"title"`
	}
	var rows []row
	err := g.DB().Ctx(ctx).Raw(`
SELECT f.id, f.appointment_id, f.kind, f.owner_name, f.matter, f.due_text, f.remind_at, m.title
FROM meeting_followup f
JOIN meeting_appointment m ON m.id = f.appointment_id AND m.deleted_at IS NULL
WHERE f.done = 0 AND f.remind_at IS NOT NULL AND f.remind_at <= ?
  AND `+followupAudience+`
ORDER BY f.remind_at ASC
LIMIT 50
`, gtime.Now(), userId, userId).Scan(&rows)
	if err != nil {
		glog.Warningf(ctx, "查询跟进提醒失败: %v", err)
		return nil, err
	}
	out := make([]DueFollowup, 0, len(rows))
	for _, r := range rows {
		item := DueFollowup{
			FollowupItem: FollowupItem{
				Id: r.Id, Kind: r.Kind, Owner: r.Owner, Matter: r.Matter, Due: r.Due, Done: false,
			},
			MeetingId: r.AppointmentId,
			Title:     r.Title,
		}
		if r.RemindAt != nil {
			item.RemindAt = r.RemindAt.Format("Y-m-d\\TH:i:sP")
		}
		out = append(out, item)
	}
	return out, nil
}

func trimFollow(s string, n int) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}
