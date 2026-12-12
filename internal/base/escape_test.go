package base

import "testing"

func makeValue(n int) *int { return &n }

var numberResult int
var pointerResult *int

//go test -run '^$' -bench . -benchmem ./internal/base/escape_test.go
//go test -run '^$' -gcflags='-m=2' ./internal/base/escape_test.go

func BenchmarkLocal(b *testing.B) {
    for i := 0; i < b.N; i++ {
        numberResult = *makeValue(i)
    }
}

func BenchmarkRetained(b *testing.B) {
    for i := 0; i < b.N; i++ {
        pointerResult = makeValue(i)
    }
}

