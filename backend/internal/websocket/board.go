package websocket

import (
	"encoding/json"
	"unicode/utf8"

	"github.com/gogf/gf/v2/net/ghttp"
)

// 批注、激光笔和水印只在这场会的内存里转发。坐标是画面宽高的 0 到 1，
// 这样不同分辨率的参会人看到的是同一处，而不是对方屏幕上的像素。

type inkPoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type inkStroke struct {
	Tool   string     `json:"tool"`
	Color  string     `json:"color"`
	Width  float64    `json:"width"`
	Points []inkPoint `json:"points"`
	Text   string     `json:"text,omitempty"`
}

type laserDot struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type boardMark struct {
	Enabled bool   `json:"enabled"`
	Text    string `json:"text"`
	Layout  string `json:"layout"`
}

func (room *Room) pushBoard(ws *ghttp.WebSocket) {
	room.boardMu.Lock()
	strokes := append([]inkStroke(nil), room.ink...)
	dots := make(map[string]laserDot, len(room.lasers))
	for id, dot := range room.lasers {
		dots[id] = dot
	}
	var mark *boardMark
	if room.mark != nil {
		copied := *room.mark
		mark = &copied
	}
	room.boardMu.Unlock()

	if len(strokes) > 0 {
		room.sendOne(ws, WsEvent{Type: "ink", Data: map[string]interface{}{
			"op":      "reset",
			"strokes": strokes,
		}})
	}
	for id, dot := range dots {
		room.sendOne(ws, WsEvent{Type: "laser", Data: map[string]interface{}{
			"participantId": id,
			"on":            true,
			"x":             dot.X,
			"y":             dot.Y,
		}})
	}
	if mark != nil {
		room.sendOne(ws, WsEvent{Type: "mark", Data: mark})
	}
}

func (room *Room) applyInk(from *ghttp.WebSocket, raw interface{}) {
	body, _ := json.Marshal(raw)
	var payload struct {
		Op     string     `json:"op"`
		Stroke *inkStroke `json:"stroke"`
	}
	if json.Unmarshal(body, &payload) != nil {
		return
	}
	room.boardMu.Lock()
	switch payload.Op {
	case "add":
		stroke, ok := cleanStroke(payload.Stroke)
		if !ok {
			room.boardMu.Unlock()
			return
		}
		room.ink = append(room.ink, stroke)
		if len(room.ink) > 80 {
			room.ink = room.ink[len(room.ink)-80:]
		}
		payload.Stroke = &stroke
	case "undo":
		if len(room.ink) == 0 {
			room.boardMu.Unlock()
			return
		}
		room.ink = room.ink[:len(room.ink)-1]
	case "clear":
		room.ink = nil
	default:
		room.boardMu.Unlock()
		return
	}
	room.boardMu.Unlock()
	room.send(from, WsEvent{Type: "ink", Data: payload})
}

func (room *Room) applyLaser(from *ghttp.WebSocket, participantId string, raw interface{}) {
	if participantId == "" {
		return
	}
	body, _ := json.Marshal(raw)
	var payload struct {
		On bool    `json:"on"`
		X  float64 `json:"x"`
		Y  float64 `json:"y"`
	}
	if json.Unmarshal(body, &payload) != nil {
		return
	}
	room.boardMu.Lock()
	if room.lasers == nil {
		room.lasers = map[string]laserDot{}
	}
	if !payload.On || !unit(payload.X) || !unit(payload.Y) {
		delete(room.lasers, participantId)
		payload.On = false
	} else {
		room.lasers[participantId] = laserDot{X: payload.X, Y: payload.Y}
	}
	room.boardMu.Unlock()
	room.send(from, WsEvent{Type: "laser", Data: map[string]interface{}{
		"participantId": participantId,
		"on":            payload.On,
		"x":             payload.X,
		"y":             payload.Y,
	}})
}

func (room *Room) clearLaser(participantId string) {
	if participantId == "" {
		return
	}
	room.boardMu.Lock()
	_, ok := room.lasers[participantId]
	if ok {
		delete(room.lasers, participantId)
	}
	room.boardMu.Unlock()
	if !ok {
		return
	}
	room.broadcast(WsEvent{Type: "laser", Data: map[string]interface{}{
		"participantId": participantId,
		"on":            false,
	}})
}

func (room *Room) applyMark(from *ghttp.WebSocket, raw interface{}) {
	body, _ := json.Marshal(raw)
	var mark boardMark
	if json.Unmarshal(body, &mark) != nil || !validLayout(mark.Layout) {
		return
	}
	mark.Text = trimRunes(mark.Text, 40)
	room.boardMu.Lock()
	room.mark = &mark
	copied := mark
	room.boardMu.Unlock()
	room.send(from, WsEvent{Type: "mark", Data: &copied})
}

func cleanStroke(in *inkStroke) (inkStroke, bool) {
	if in == nil || !validTool(in.Tool) || !validColor(in.Color) {
		return inkStroke{}, false
	}
	if in.Width < 1 || in.Width > 24 {
		return inkStroke{}, false
	}
	if len(in.Points) == 0 || len(in.Points) > 300 {
		return inkStroke{}, false
	}
	points := make([]inkPoint, 0, len(in.Points))
	for _, p := range in.Points {
		if !unit(p.X) || !unit(p.Y) {
			return inkStroke{}, false
		}
		points = append(points, p)
	}
	text := ""
	if in.Tool == "text" {
		text = trimRunes(in.Text, 80)
		if text == "" {
			return inkStroke{}, false
		}
	}
	return inkStroke{Tool: in.Tool, Color: in.Color, Width: in.Width, Points: points, Text: text}, true
}

func unit(v float64) bool {
	return v >= 0 && v <= 1
}

func validTool(tool string) bool {
	switch tool {
	case "pen", "highlighter", "line", "rect", "arrow", "text", "eraser":
		return true
	default:
		return false
	}
}

func validLayout(layout string) bool {
	switch layout {
	case "br", "center", "tile", "diagonal":
		return true
	default:
		return false
	}
}

func validColor(color string) bool {
	if len(color) != 7 || color[0] != '#' {
		return false
	}
	for _, c := range color[1:] {
		switch {
		case c >= '0' && c <= '9', c >= 'a' && c <= 'f', c >= 'A' && c <= 'F':
		default:
			return false
		}
	}
	return true
}

func trimRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	runes := []rune(s)
	return string(runes[:n])
}
