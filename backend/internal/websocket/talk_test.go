package websocket

import "testing"

func TestDecideTalk(t *testing.T) {
	idle, ok, _ := decideTalk(TalkFloor{}, "a", TalkCommand{Action: "peek"})
	if !ok || idle.Scope != "all" || idle.Duplex != "full" || len(idle.Audience) != 0 {
		t.Fatalf("idle floor = %+v ok=%v", idle, ok)
	}

	if _, ok, reason := decideTalk(idle, "a", TalkCommand{Action: "configure", Scope: "individual", Duplex: "half"}); ok || reason != "target" {
		t.Fatalf("individual without target: ok=%v reason=%s", ok, reason)
	}
	one, ok, reason := decideTalk(idle, "a", TalkCommand{Action: "configure", Scope: "individual", Duplex: "half", Audience: []string{"b"}})
	if !ok || reason != "" || one.HolderId != "" || len(one.Audience) != 2 || one.Audience[0] != "a" || one.Audience[1] != "b" {
		t.Fatalf("individual = %+v ok=%v reason=%s", one, ok, reason)
	}
	if _, ok, reason := decideTalk(one, "c", TalkCommand{Action: "acquire"}); ok || reason != "audience" {
		t.Fatalf("outsider acquire: ok=%v reason=%s", ok, reason)
	}
	held, ok, reason := decideTalk(one, "a", TalkCommand{Action: "acquire"})
	if !ok || held.HolderId != "a" || held.Locked {
		t.Fatalf("half acquire = %+v ok=%v reason=%s", held, ok, reason)
	}
	if _, ok, reason := decideTalk(held, "b", TalkCommand{Action: "acquire"}); ok || reason != "busy" {
		t.Fatalf("preempt without force: ok=%v reason=%s", ok, reason)
	}
	forced, ok, _ := decideTalk(held, "b", TalkCommand{Action: "acquire", Force: true})
	if !ok || forced.HolderId != "b" || !forced.Locked || forced.Scope != "individual" {
		t.Fatalf("force = %+v ok=%v", forced, ok)
	}
	if _, ok, reason := decideTalk(forced, "a", TalkCommand{Action: "acquire", Force: true}); ok || reason != "busy" {
		t.Fatalf("locked force: ok=%v reason=%s", ok, reason)
	}

	full, ok, _ := decideTalk(one, "a", TalkCommand{Action: "configure", Scope: "individual", Duplex: "full", Audience: []string{"b"}})
	if !ok || full.Duplex != "full" || full.HolderId != "" {
		t.Fatalf("full duplex = %+v", full)
	}
	if _, ok, reason := decideTalk(full, "a", TalkCommand{Action: "acquire"}); ok || reason != "duplex" {
		t.Fatalf("acquire during full: ok=%v reason=%s", ok, reason)
	}

	group, ok, reason := decideTalk(idle, "a", TalkCommand{Action: "configure", Scope: "group", Duplex: "half", Audience: []string{"b", "c"}})
	if !ok || reason != "" || len(group.Audience) != 3 {
		t.Fatalf("group = %+v ok=%v reason=%s", group, ok, reason)
	}
	if _, ok, reason := decideTalk(idle, "a", TalkCommand{Action: "configure", Scope: "group", Duplex: "full"}); ok || reason != "group" {
		t.Fatalf("empty group: ok=%v reason=%s", ok, reason)
	}

	allHalf, ok, _ := decideTalk(held, "a", TalkCommand{Action: "configure", Scope: "all", Duplex: "half"})
	if !ok || allHalf.Scope != "all" || len(allHalf.Audience) != 0 || allHalf.HolderId != "" {
		t.Fatalf("all half = %+v", allHalf)
	}
	released, ok, _ := decideTalk(held, "a", TalkCommand{Action: "release"})
	if !ok || released.HolderId != "" || released.Scope != "individual" || released.Duplex != "half" {
		t.Fatalf("release = %+v", released)
	}
	kept, ok, _ := decideTalk(held, "b", TalkCommand{Action: "release"})
	if !ok || kept.HolderId != "a" {
		t.Fatalf("other release = %+v", kept)
	}
}

func TestAllowsMicRespectsLaunchKind(t *testing.T) {
	h := &Hub{rooms: map[int64]*Room{}}
	h.SetLaunchKind(9, "scheduled")
	room := h.rooms[9]
	room.talkMu.Lock()
	room.talk = TalkFloor{Scope: "all", Duplex: "half", HolderId: "a"}
	room.talkMu.Unlock()
	if ok, reason := h.AllowsMic(9, "b"); !ok || reason != "" {
		t.Fatalf("non-voice must allow mic: ok=%v reason=%s", ok, reason)
	}
	h.SetLaunchKind(9, "voice")
	if ok, reason := h.AllowsMic(9, "b"); ok || reason != "busy" {
		t.Fatalf("voice half must gate mic: ok=%v reason=%s", ok, reason)
	}
}

func TestMicAllowed(t *testing.T) {
	if ok, reason := micAllowed(TalkFloor{}, "a"); !ok || reason != "" {
		t.Fatalf("open floor: ok=%v reason=%s", ok, reason)
	}
	half := TalkFloor{Scope: "all", Duplex: "half", Audience: []string{}}
	if ok, reason := micAllowed(half, "a"); ok || reason != "busy" {
		t.Fatalf("half without holder: ok=%v reason=%s", ok, reason)
	}
	half.HolderId = "a"
	if ok, reason := micAllowed(half, "a"); !ok || reason != "" {
		t.Fatalf("holder: ok=%v reason=%s", ok, reason)
	}
	if ok, reason := micAllowed(half, "b"); ok || reason != "busy" {
		t.Fatalf("other speaker: ok=%v reason=%s", ok, reason)
	}
	single := TalkFloor{Scope: "individual", Duplex: "full", Audience: []string{"a", "b"}}
	if ok, reason := micAllowed(single, "c"); ok || reason != "audience" {
		t.Fatalf("outsider: ok=%v reason=%s", ok, reason)
	}
	if ok, reason := micAllowed(single, "b"); !ok || reason != "" {
		t.Fatalf("audience member: ok=%v reason=%s", ok, reason)
	}
}
