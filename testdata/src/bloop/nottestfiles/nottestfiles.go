package nottestfiles

import "testing"

func BenchmarkHelper(b *testing.B) {
	for i := 0; i < b.N; i++ { // want `b\.N loop could be replaced by b\.Loop\(\) in BenchmarkHelper`
		_ = 1
	}
}
