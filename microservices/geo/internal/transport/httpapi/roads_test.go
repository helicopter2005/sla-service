package httpapi

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMatrix(t *testing.T) {
	for _, test := range []struct {
		body   string
		status int
	}{
		{`{"points":[{"latitude":57,"longitude":65},{"latitude":57.1,"longitude":65.1}]}`, 200},
		{`{"points":[{},{}]}`, 400},
		{`{"points":[{"latitude":91,"longitude":65},{"latitude":57,"longitude":65}]}`, 400},
	} {
		w := httptest.NewRecorder()
		route(w, httptest.NewRequest("POST", "/", strings.NewReader(test.body)), "matrix", true, w.WriteHeader)
		if w.Code != test.status {
			t.Fatal(w.Code)
		}
		if test.status == 200 {
			var m struct{ Durations [][]int }
			if json.Unmarshal(w.Body.Bytes(), &m) != nil || m.Durations[0][1] == m.Durations[1][0] {
				t.Fatal("direction")
			}
		}
	}
}
