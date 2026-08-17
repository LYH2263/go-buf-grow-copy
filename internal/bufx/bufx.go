package bufx

func Grow(b []byte, n int) []byte {
	if n <= len(b) {
		return b[:n]
	}
	if cap(b) >= n {
		old := len(b)
		out := b[:n]
		for i := old; i < n; i++ {
			out[i] = 0
		}
		return out
	}
	out := make([]byte, n)
	copy(out, b)
	return out
}
