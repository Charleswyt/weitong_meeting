package service

import "testing"

func TestFormatMeetingAt(t *testing.T) {
	if got := formatMeetingAt("2026-11-29 08:58:04"); got != "2026-11-29 08:58:04" {
		t.Fatalf("无时区的库内时间不应被改写，得到 %s", got)
	}
	if got := formatMeetingAt("2026-11-29T00:58:04Z"); got != "2026-11-29 08:58:04" {
		t.Fatalf("带时区的时刻应换算成北京时间，得到 %s", got)
	}
	if got := formatMeetingAt(""); got != "" {
		t.Fatalf("空时刻应保持空，得到 %q", got)
	}
}
