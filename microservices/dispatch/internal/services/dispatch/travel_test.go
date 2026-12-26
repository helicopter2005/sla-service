package dispatch

import "testing"

func TestPlannedSeconds(t *testing.T) {
	if plannedSeconds(nil, 1.8) != -1 {
		t.Fatal("unreachable pair became available")
	}
	for raw, want := range map[float64]int{-1: -1, 0: 0, 38.2: 69, 60: 108, 366.6: 660, 504.4: 908, 600: 1080} {
		if got := plannedSeconds(&raw, 1.8); got != want {
			t.Errorf("%v seconds: got %d, want %d", raw, got, want)
		}
	}
}
