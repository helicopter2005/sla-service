package geo

import "testing"

func TestDirectedTable(t *testing.T) {
	for _, tc := range []struct {
		d, m string
		ok   bool
	}{
		{"[[0,null],[7,0]]", "[[0,null],[80,0]]", true},
		{"[[0,null],[7,0]]", "[[0,0],[80,0]]", false},
		{"[[0,-2],[7,0]]", "[[0,1],[80,0]]", false},
		{"[[0,2],[7,0]]", "[[0,1],[80]]", false},
		{"null", "null", false},
	} {
		if validTable([]byte(tc.d), []byte(tc.m), 2) != tc.ok {
			t.Fatal(tc)
		}
	}
}
func TestIncompleteRoute(t *testing.T) {
	if validRoute([]byte(`[{"distance":10,"duration":2,"geometry":{"type":"LineString","coordinates":[[65,57],[65,58]]},"legs":[{}]}]`), 2) {
		t.Fatal("missing metrics")
	}
}
