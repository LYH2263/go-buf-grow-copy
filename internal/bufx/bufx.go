package bufx

func Grow(b []byte, n int) []byte {
	if cap(b) < n {
		nb := make([]byte, n)
		copy(nb, b)
		return nb
	}
	// BUG: extend into dirty capacity without zeroing
	return b[:n]
}
