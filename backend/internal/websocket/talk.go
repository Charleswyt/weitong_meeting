package websocket

import (
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"
)

// TalkFloor 是语音对讲的呼叫。空 Audience 且 Scope 为 all 表示全呼，迟到的人也在范围内。
// 全双工没有独占话权；半双工由 HolderId 独占，Locked 表示这次发言不能被强制打断。
type TalkFloor struct {
	Scope    string   `json:"scope"`
	Duplex   string   `json:"duplex"`
	Audience []string `json:"audience"`
	HolderId string   `json:"holderId"`
	Locked   bool     `json:"locked"`
}

// TalkCommand 是一次话权请求。configure 改呼叫范围和双工，acquire 只在半双工里抢话权。
type TalkCommand struct {
	Action   string
	Scope    string
	Duplex   string
	Audience []string
	Force    bool
}

func idleFloor() TalkFloor {
	return TalkFloor{Scope: "all", Duplex: "full", Audience: []string{}}
}

func normalizeFloor(f TalkFloor) TalkFloor {
	if f.Scope != "individual" && f.Scope != "group" && f.Scope != "all" {
		f.Scope = "all"
	}
	if f.Duplex != "half" && f.Duplex != "full" {
		f.Duplex = "full"
	}
	if f.Audience == nil || f.Scope == "all" {
		f.Audience = []string{}
	}
	return f
}

// decideTalk 计算下一次呼叫。granted 为假时 next 仍是原呼叫。
// 单呼必须正好再选一个人，组呼至少再选一个人，全呼不收名单。
// 全双工清掉独占话权，范围内的人都可以开麦。半双工只有 HolderId 能开麦。
// Force 可以打断未锁定的半双工，并把自己锁住。
func decideTalk(floor TalkFloor, selfId string, cmd TalkCommand) (next TalkFloor, granted bool, reason string) {
	floor = normalizeFloor(floor)
	switch cmd.Action {
	case "peek", "":
		return floor, true, ""
	case "release":
		if floor.HolderId != selfId {
			return floor, true, ""
		}
		floor.HolderId = ""
		floor.Locked = false
		return floor, true, ""
	case "configure":
		return configureTalk(floor, selfId, cmd)
	case "acquire":
		if selfId == "" {
			return floor, false, "audience"
		}
		if floor.Duplex != "half" {
			return floor, false, "duplex"
		}
		if !talkIncludes(floor, selfId) {
			return floor, false, "audience"
		}
		if floor.HolderId != "" && floor.HolderId != selfId {
			if floor.Locked || !cmd.Force {
				return floor, false, "busy"
			}
			floor.HolderId = selfId
			floor.Locked = true
			return floor, true, ""
		}
		floor.HolderId = selfId
		if cmd.Force {
			floor.Locked = true
		}
		return floor, true, ""
	default:
		return floor, false, "action"
	}
}

func configureTalk(floor TalkFloor, selfId string, cmd TalkCommand) (TalkFloor, bool, string) {
	if cmd.Scope != "individual" && cmd.Scope != "group" && cmd.Scope != "all" {
		return floor, false, "scope"
	}
	if cmd.Duplex != "half" && cmd.Duplex != "full" {
		return floor, false, "duplex"
	}
	audience := []string{}
	if cmd.Scope != "all" {
		audience = withTalkSelf(cmd.Audience, selfId)
		others := 0
		for _, id := range audience {
			if id != selfId {
				others++
			}
		}
		if cmd.Scope == "individual" && others != 1 {
			return floor, false, "target"
		}
		if cmd.Scope == "group" && others < 1 {
			return floor, false, "group"
		}
	}
	return TalkFloor{Scope: cmd.Scope, Duplex: cmd.Duplex, Audience: audience}, true, ""
}

// micAllowed 判断这个人现在能不能发布麦克风。全呼全双工不限制。
// 半双工只有当前持有话权的人可以推流，呼叫范围外的人一律不行。
func micAllowed(floor TalkFloor, participantId string) (bool, string) {
	floor = normalizeFloor(floor)
	if floor.Scope == "all" && floor.Duplex == "full" {
		return true, ""
	}
	if !talkIncludes(floor, participantId) {
		return false, "audience"
	}
	if floor.Duplex == "half" && floor.HolderId != participantId {
		return false, "busy"
	}
	return true, ""
}

// SetLaunchKind 入会后写入本场类型；话权开麦门控只对 voice 生效。
func (h *Hub) SetLaunchKind(meetingId int64, kind string) {
	if meetingId == 0 {
		return
	}
	room := h.ensureRoom(meetingId)
	room.talkMu.Lock()
	room.launchKind = strings.TrimSpace(strings.ToLower(kind))
	room.talkMu.Unlock()
}

// AllowsMic 给发布接口用。房间还没建起来时按全呼全双工放行；
// 非语音会议（含未标注 kind）不受话权影响，避免视频会误中半双工门禁。
func (h *Hub) AllowsMic(meetingId int64, participantId string) (bool, string) {
	h.mu.Lock()
	room, ok := h.rooms[meetingId]
	h.mu.Unlock()
	if !ok {
		return true, ""
	}
	room.talkMu.Lock()
	defer room.talkMu.Unlock()
	if room.launchKind != "voice" {
		return true, ""
	}
	return micAllowed(room.talk, participantId)
}

func talkIncludes(f TalkFloor, id string) bool {
	if id == "" {
		return false
	}
	if f.Scope == "all" {
		return true
	}
	for _, x := range f.Audience {
		if x == id {
			return true
		}
	}
	return false
}

func withTalkSelf(ids []string, selfId string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(ids)+1)
	if selfId != "" && len(selfId) <= 80 {
		seen[selfId] = true
		out = append(out, selfId)
	}
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] || len(id) > 80 {
			continue
		}
		seen[id] = true
		out = append(out, id)
		if len(out) >= 64 {
			break
		}
	}
	return out
}

// ApplyTalk 更新房间呼叫，并在变化后通知房间里的所有连接。
func (h *Hub) ApplyTalk(meetingId int64, selfId string, cmd TalkCommand) (TalkFloor, bool, string) {
	room := h.ensureRoom(meetingId)
	room.talkMu.Lock()
	next, granted, reason := decideTalk(room.talk, selfId, cmd)
	changed := granted && talkChanged(room.talk, next)
	if granted {
		room.talk = next
	}
	floor := room.talk
	if floor.Audience == nil {
		floor.Audience = []string{}
	}
	room.talkMu.Unlock()
	if changed {
		h.BroadcastControl(meetingId, 0, WsEvent{Type: "talk", Data: floor})
	}
	return floor, granted, reason
}

func (room *Room) pushTalk(ws *ghttp.WebSocket) {
	room.talkMu.Lock()
	floor := room.talk
	if floor.Audience == nil {
		floor.Audience = []string{}
	}
	if floor.Scope == "" {
		floor = idleFloor()
	}
	room.talkMu.Unlock()
	room.sendOne(ws, WsEvent{Type: "talk", Data: floor})
}

func talkChanged(a, b TalkFloor) bool {
	a = normalizeFloor(a)
	b = normalizeFloor(b)
	if a.Scope != b.Scope || a.Duplex != b.Duplex || a.HolderId != b.HolderId || a.Locked != b.Locked || len(a.Audience) != len(b.Audience) {
		return true
	}
	for i := range a.Audience {
		if a.Audience[i] != b.Audience[i] {
			return true
		}
	}
	return false
}
