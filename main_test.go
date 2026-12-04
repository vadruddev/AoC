package main

import (
	"testing"

	dayfuncs "github.com/vadruddev/AoC/dayFuncs"
)

func BenchmarkTest(b *testing.B) {
	b.StopTimer()
	trees := readTreeMap("./inputs/robotProgram.txt")
	b.StartTimer()

	for b.Loop() {
		dayfuncs.CountTreeSquares(trees)
	}
}
