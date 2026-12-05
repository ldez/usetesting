package basic

import "testing"

func BenchmarkForLess(b *testing.B) {
	for i := 0; i < b.N; i++ { // want `b\.N loop could be replaced by b\.Loop\(\) in BenchmarkForLess`
		_ = 1
	}
}

func BenchmarkForGreater(b *testing.B) {
	for n := 0; b.N > n; n++ { // want `b\.N loop could be replaced by b\.Loop\(\) in BenchmarkForGreater`
		_ = 1
	}
}

func BenchmarkRangeBare(b *testing.B) {
	for range b.N { // want `b\.N loop could be replaced by b\.Loop\(\) in BenchmarkRangeBare`
		_ = 1
	}
}

func BenchmarkRangeBlank(b *testing.B) {
	for _ = range b.N { // want `b\.N loop could be replaced by b\.Loop\(\) in BenchmarkRangeBlank`
		_ = 1
	}
}

func BenchmarkForShadowed(b *testing.B) {
	for i := 0; i < b.N; i++ { // want `b\.N loop could be replaced by b\.Loop\(\) in BenchmarkForShadowed`
		i := 42
		_ = i
	}
}

func BenchmarkSubBenchmarks(b *testing.B) {
	b.Run("sameName", func(b *testing.B) {
		for i := 0; i < b.N; i++ { // want `b\.N loop could be replaced by b\.Loop\(\) in BenchmarkSubBenchmarks`
			_ = 1
		}
	})

	b.Run("differentName", func(sb *testing.B) {
		for range sb.N { // want `sb\.N loop could be replaced by sb\.Loop\(\) in BenchmarkSubBenchmarks`
			_ = 1
		}
	})
}

func BenchmarkResetTimerBeforeLoop(b *testing.B) {
	x := 1
	b.ResetTimer()
	for i := 0; i < b.N; i++ { // want `b\.N loop could be replaced by b\.Loop\(\) in BenchmarkResetTimerBeforeLoop`
		_ = x
	}
}

func BenchmarkBNAfterLoop(b *testing.B) {
	for i := 0; i < b.N; i++ { // want `b\.N loop could be replaced by b\.Loop\(\) in BenchmarkBNAfterLoop`
		_ = 1
	}
	b.ReportMetric(float64(b.N), "ops")
}

func helperBenchmark(b *testing.B) {
	for i := 0; i < b.N; i++ { // want `b\.N loop could be replaced by b\.Loop\(\) in helperBenchmark`
		_ = 1
	}
}

// Negative cases: must NOT be reported.

func BenchmarkForVarUsed(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = i
	}
}

func BenchmarkRangeVarUsed(b *testing.B) {
	for i := range b.N {
		_ = i
	}
}

func BenchmarkBNUsedInBody(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = b.N
	}
}

func BenchmarkBNUsedBeforeLoop(b *testing.B) {
	data := make([]int, b.N)
	for i := 0; i < b.N; i++ {
		_ = data
	}
}

func BenchmarkMultipleBNLoops(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = 1
	}
	for range b.N {
		_ = 2
	}
}

func BenchmarkAlreadyUsesLoop(b *testing.B) {
	for b.Loop() {
		_ = 1
	}
	for i := 0; i < b.N; i++ {
		_ = 2
	}
}

func BenchmarkResetTimerInsideLoop(b *testing.B) {
	for i := 0; i < b.N; i++ {
		b.ResetTimer()
		_ = 1
	}
}

func BenchmarkStopTimerInsideLoop(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = 1
		b.StopTimer()
	}
}

func BenchmarkStopTimerInsideRangeLoop(b *testing.B) {
	for range b.N {
		_ = 1
		b.StopTimer()
	}
}

func BenchmarkStartTimerInsideLoop(b *testing.B) {
	for i := 0; i < b.N; i++ {
		b.StartTimer()
		_ = 1
	}
}

func BenchmarkStartStopTimerAroundLoopBody(b *testing.B) {
	b.StopTimer()
	for i := 0; i < b.N; i++ {
		b.StartTimer()
		_ = 1
		b.StopTimer()
	}
}

func BenchmarkStopTimerBeforeLoop(b *testing.B) {
	b.StopTimer()
	for i := 0; i < b.N; i++ {
		_ = 1
	}
}

func BenchmarkOuterVarAssigned(b *testing.B) {
	var i int
	for i = 0; i < b.N; i++ {
		_ = 1
	}
	_ = i
}

func BenchmarkOuterRangeVarAssigned(b *testing.B) {
	var i int
	for i = range b.N {
		_ = 1
	}
	_ = i
}

func BenchmarkNonZeroInitAndLessEqual(b *testing.B) {
	for i := 1; i < b.N; i++ {
		_ = 1
	}
	for i := 0; i <= b.N; i++ {
		_ = 1
	}
}

type fakeB struct {
	N int
}

func TestFakeBStruct(t *testing.T) {
	b := &fakeB{N: 10}
	for i := 0; i < b.N; i++ {
		_ = t
	}
}

func nonBenchmarkFunc() {
	b := &fakeB{N: 10}
	for range b.N {
		_ = 1
	}
}
