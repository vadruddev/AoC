package main

import (
	"testing"

	dayfuncs "github.com/vadruddev/AoC/dayFuncs"
)

func BenchmarkTest(b *testing.B) {
	b.StopTimer()
	trees := readTreeMap("./inputs/treesMap.txt")
	b.StartTimer()

	for b.Loop() {
		dayfuncs.CountWeirdTreeSquares(trees)
	}
}
