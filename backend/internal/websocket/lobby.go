package websocket

import (
	"sync"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
)

// LobbyEntry 是等候室里还没被主持人放行的人。
// 三方没有准入接口，所以门禁只活在本域：未放行前不进三方、不占参会名额。
type LobbyEntry struct {
	UserId        int64  `json:"userId"`
	DisplayName   string `json:"displayName"`
	RequestedAtMs int64  `json:"requestedAtMs"`
}

type lobbyState struct {
	mu       sync.Mutex
	waiting  map[int64]LobbyEntry
	admitted map[int64]struct{}
	rejected map[int64]struct{}
}

func (room *Room) lobbyOf() *lobbyState {
	if room.lobby == nil {
		room.lobby = &lobbyState{
			waiting:  map[int64]LobbyEntry{},
			admitted: map[int64]struct{}{},
			rejected: map[int64]struct{}{},
		}
	}
	return room.lobby
}

func (h *Hub) LobbySnapshot(meetingId int64) []LobbyEntry {
	h.mu.Lock()
	room, ok := h.rooms[meetingId]
	h.mu.Unlock()
	if !ok {
		return nil
	}
	return room.lobbySnapshot()
}

func (room *Room) lobbySnapshot() []LobbyEntry {
	st := room.lobbyOf()
	st.mu.Lock()
	defer st.mu.Unlock()
	out := make([]LobbyEntry, 0, len(st.waiting))
	for _, e := range st.waiting {
		out = append(out, e)
	}
	return out
}

func (room *Room) pushLobby(ws *ghttp.WebSocket) {
	entries := room.lobbySnapshot()
	room.sendOne(ws, WsEvent{Type: "lobby", Data: map[string]interface{}{"entries": entries}})
}

func (h *Hub) UpsertLobby(meetingId int64, userId int64, displayName string) ([]LobbyEntry, bool) {
	if meetingId == 0 || userId == 0 {
		return nil, false
	}
	room := h.ensureRoom(meetingId)
	st := room.lobbyOf()
	st.mu.Lock()
	if _, ok := st.admitted[userId]; ok {
		st.mu.Unlock()
		return room.lobbySnapshot(), false
	}
	if _, ok := st.rejected[userId]; ok {
		st.mu.Unlock()
		return room.lobbySnapshot(), false
	}
	name := trimRunes(displayName, 40)
	if name == "" {
		name = "等候成员"
	}
	st.waiting[userId] = LobbyEntry{
		UserId:        userId,
		DisplayName:   name,
		RequestedAtMs: time.Now().UnixMilli(),
	}
	st.mu.Unlock()
	entries := room.lobbySnapshot()
	room.broadcast(WsEvent{Type: "lobby", Data: map[string]interface{}{"entries": entries}})
	return entries, true
}

func (h *Hub) IsLobbyAdmitted(meetingId, userId int64) bool {
	h.mu.Lock()
	room, ok := h.rooms[meetingId]
	h.mu.Unlock()
	if !ok || room.lobby == nil {
		return false
	}
	st := room.lobby
	st.mu.Lock()
	defer st.mu.Unlock()
	_, ok = st.admitted[userId]
	return ok
}

func (h *Hub) IsLobbyRejected(meetingId, userId int64) bool {
	h.mu.Lock()
	room, ok := h.rooms[meetingId]
	h.mu.Unlock()
	if !ok || room.lobby == nil {
		return false
	}
	st := room.lobby
	st.mu.Lock()
	defer st.mu.Unlock()
	_, ok = st.rejected[userId]
	return ok
}

func (h *Hub) AdmitLobby(meetingId, userId int64) ([]LobbyEntry, bool) {
	room := h.ensureRoom(meetingId)
	st := room.lobbyOf()
	st.mu.Lock()
	_, waiting := st.waiting[userId]
	delete(st.waiting, userId)
	delete(st.rejected, userId)
	st.admitted[userId] = struct{}{}
	st.mu.Unlock()
	entries := room.lobbySnapshot()
	room.broadcast(WsEvent{Type: "lobby", Data: map[string]interface{}{"entries": entries}})
	room.broadcast(WsEvent{Type: "lobby_decision", Data: map[string]interface{}{
		"userId":   userId,
		"decision": "admit",
	}})
	return entries, waiting
}

func (h *Hub) RejectLobby(meetingId, userId int64) ([]LobbyEntry, bool) {
	room := h.ensureRoom(meetingId)
	st := room.lobbyOf()
	st.mu.Lock()
	_, waiting := st.waiting[userId]
	delete(st.waiting, userId)
	delete(st.admitted, userId)
	st.rejected[userId] = struct{}{}
	st.mu.Unlock()
	entries := room.lobbySnapshot()
	room.broadcast(WsEvent{Type: "lobby", Data: map[string]interface{}{"entries": entries}})
	room.broadcast(WsEvent{Type: "lobby_decision", Data: map[string]interface{}{
		"userId":   userId,
		"decision": "reject",
	}})
	return entries, waiting
}

func (h *Hub) ClearLobbyUser(meetingId, userId int64) {
	h.mu.Lock()
	room, ok := h.rooms[meetingId]
	h.mu.Unlock()
	if !ok || room.lobby == nil {
		return
	}
	st := room.lobby
	st.mu.Lock()
	delete(st.waiting, userId)
	st.mu.Unlock()
	room.broadcast(WsEvent{Type: "lobby", Data: map[string]interface{}{"entries": room.lobbySnapshot()}})
}
