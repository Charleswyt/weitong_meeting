package websocket

import (
	"testing"

	"github.com/gogf/gf/v2/net/ghttp"
)

func TestLobbyAdmitReject(t *testing.T) {
	h := &Hub{rooms: map[int64]*Room{}}
	// 不走 ensureRoom（会起 poll），直接挂房间。
	room := &Room{meetingId: 7, hub: h, clients: make(map[*ghttp.WebSocket]*wsClient)}
	h.rooms[7] = room

	entries, added := h.UpsertLobby(7, 14, "charles")
	if !added || len(entries) != 1 || entries[0].UserId != 14 {
		t.Fatalf("upsert = %+v %v", entries, added)
	}
	if h.IsLobbyAdmitted(7, 14) {
		t.Fatal("should wait before admit")
	}
	entries, ok := h.AdmitLobby(7, 14)
	if !ok || len(entries) != 0 || !h.IsLobbyAdmitted(7, 14) {
		t.Fatalf("admit = %+v %v", entries, ok)
	}
	h.UpsertLobby(7, 15, "guest")
	entries, ok = h.RejectLobby(7, 15)
	if !ok || !h.IsLobbyRejected(7, 15) || len(entries) != 0 {
		t.Fatalf("reject = %+v %v", entries, ok)
	}
}
