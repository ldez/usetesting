package disable

import "testing"

func BenchmarkDisabled(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = 1
	}
	for range b.N {
		_ = 2
	}
}
