package thirdparty

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestConfirmEmptyRoomRequiresMatchingRoomAndExplicitCount(t *testing.T) {
	for _, tc := range []struct {
		name, id, status string
		count            any
		want             bool
	}{
		{"empty", "room", "scheduled", 0, true},
		{"occupied", "room", "running", 1, false},
		{"unknown", "room", "running", nil, false},
		{"different room", "old", "scheduled", 0, false},
		{"already ended", "room", "ended", 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/conference/meetings/12345678" {
					t.Errorf("unexpected path %s", r.URL.Path)
				}
				room := map[string]any{"meetingId": tc.id, "meetingNumber": "12345678", "status": tc.status}
				if tc.count != nil {
					room["participantCount"] = tc.count
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"meeting": room})
			}))
			defer server.Close()
			t.Setenv("THIRDPARTY_CONFERENCE_BASEURL", server.URL)
			if got := New().ConfirmEmptyRoom(context.Background(), "test", "12345678", "room"); got != tc.want {
				t.Fatalf("confirmed empty = %t, want %t", got, tc.want)
			}
		})
	}
}
