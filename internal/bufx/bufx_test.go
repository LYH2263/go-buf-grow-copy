package bufx

import "testing"

func TestGrowZeroed(t *testing.T) {
	base := make([]byte, 2, 8)
	base[0], base[1] = 1, 2
	view := base[:8]
	for i := 2; i < 8; i++ {
		view[i] = 0xFF
	}
	b := base[:2]
	out := Grow(b, 5)
	if len(out) != 5 || out[0] != 1 || out[1] != 2 {
		t.Fatalf("%v", out)
	}
	for i := 2; i < 5; i++ {
		if out[i] != 0 {
			t.Fatalf("dirty %v", out)
		}
	}
}
