package main

import (
	"testing"

	dayfuncs "github.com/vadruddev/AoC/dayFuncs"
)

func BenchmarkFindThingamabobsIds(b *testing.B) {
	b.StopTimer()
	lines := readChars("./inputs/robotProgram.txt")
	b.StartTimer()

	for b.Loop() {
		dayfuncs.FindThingamabobsIds(lines)
	}

}
