package service

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"cloud-conference-backend/internal/session"
	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

func TestEmptyTimeoutNeedsAnEmptyRoom(t *testing.T) {
	ctx := context.Background()
	t.Setenv("WEITONG_OCEAN_ACCOUNT_KEY", "")
	node := gdb.ConfigNode{Type: "sqlite", Link: "sqlite::@file(" + filepath.Join(t.TempDir(), "rooms.db") + ")"}
	if err := gdb.SetConfigGroup(gdb.DefaultGroupName, gdb.ConfigGroup{node}); err != nil {
		t.Fatal(err)
	}
	db := g.DB()
	for _, query := range []string{
		"CREATE TABLE meeting_appointment (ID INTEGER PRIMARY KEY, CREATOR_ID INTEGER, STATUS TEXT, START_TIME TIMESTAMP, DELETED_AT TIMESTAMP)",
		"INSERT INTO meeting_appointment(ID, CREATOR_ID, STATUS) VALUES (1, 10, 'running')",
	} {
		if _, err := db.Exec(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	s := NewMeetingService(nil)
	registry := session.NewRegistry()
	id := int64(1)
	grace := 5 * time.Minute
	s.emptySince[id] = time.Now().Add(-2 * grace)
	registry.Join(id, "12345678", "shared-room", &session.Session{UserId: 20})
	s.AutoEndIfEmpty(ctx, registry, grace)
	if _, exists := s.emptySince[id]; exists {
		t.Fatal("guest alone must clear the empty-room timer")
	}
	registry.Leave(id, 20)
	left := time.Now()
	s.AutoEndIfEmpty(ctx, registry, grace)
	if s.emptySince[id].Before(left) {
		t.Fatal("the grace period must start after the last guest leaves")
	}
	s.emptySince[id] = left.Add(-2 * grace)
	if ended := s.AutoEndIfEmpty(ctx, registry, grace); ended != 0 {
		t.Fatal("an unconfirmed media stop must be retried")
	}
	t.Setenv("WEITONG_OCEAN_ACCOUNT_KEY", "test-federation-mode")
	delete(s.emptySince, id)
	s.AutoEndIfEmpty(ctx, registry, grace)
	if _, exists := s.emptySince[id]; exists {
		t.Fatal("media service owns the empty timeout for federated rooms")
	}
}
