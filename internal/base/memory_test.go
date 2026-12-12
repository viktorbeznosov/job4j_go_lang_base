package base

import (
	"testing"
)

var buildResult []int

func benchmarkBuild(b *testing.B, n int, reserve bool) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buildResult = Build(n, reserve)
	}
	// чтобы компилятор не устранил запись
	_ = buildResult
}

func BenchmarkBuild_NoReserve_100(b *testing.B) {
    benchmarkBuild(b, 100, false)
}

func BenchmarkBuild_Reserve_100(b *testing.B) {
    benchmarkBuild(b, 100, true)
}

func BenchmarkBuild_NoReserve_10000(b *testing.B) {
    benchmarkBuild(b, 10000, false)
}

func BenchmarkBuild_Reserve_10000(b *testing.B) {
    benchmarkBuild(b, 10000, true)
}

func TestBuild_Content(t *testing.T) {
	for _, n := range []int{0, 1, 1000} {
		for _, reserve := range []bool{false, true} {
			got := Build(n, reserve)
			want := make([]int, n)
			for i := range want {
				want[i] = i
			}

			if len(got) != len(want) {
				t.Fatalf("n=%d reserve=%v: len=%d, want %d", n, reserve, len(got), len(want))
			}
			for i := range want {
				if got[i] != want[i] {
					t.Fatalf("n=%d reserve=%v: got[%d]=%d, want %d", n, reserve, i, got[i], want[i])
				}
			}
		}
	}
}


