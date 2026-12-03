package websocket

import "testing"

func TestCleanStroke(t *testing.T) {
	ok, yes := cleanStroke(&inkStroke{
		Tool: "pen", Color: "#ef4444", Width: 5,
		Points: []inkPoint{{X: 0.1, Y: 0.2}, {X: 0.4, Y: 0.5}},
	})
	if !yes || len(ok.Points) != 2 {
		t.Fatalf("valid stroke rejected: %+v %v", ok, yes)
	}
	if _, yes := cleanStroke(&inkStroke{Tool: "laser", Color: "#ef4444", Width: 5, Points: []inkPoint{{X: 0.1, Y: 0.2}}}); yes {
		t.Fatal("laser is not a stored stroke")
	}
	if _, yes := cleanStroke(&inkStroke{Tool: "text", Color: "#ffffff", Width: 5, Points: []inkPoint{{X: 0.2, Y: 0.2}}}); yes {
		t.Fatal("empty text rejected")
	}
	long := ""
	for i := 0; i < 50; i++ {
		long += "中"
	}
	if got := trimRunes(long, 40); len([]rune(got)) != 40 {
		t.Fatalf("trim = %d", len([]rune(got)))
	}
}
