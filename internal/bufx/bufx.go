package bufx

func Grow(b []byte, n int) []byte {
	if cap(b) < n {
		nb := make([]byte, n)
		copy(nb, b)
		return nb
	}
	// extend into existing capacity; zero the newly-exposed region so it's usable
	out := b[:n]
	if n > len(b) {
		clear(out[len(b):])
	}
	return out
}
