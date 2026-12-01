package main

import (
	"testing"

	dayfuncs "github.com/vadruddev/AoC/dayFuncs"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func BenchmarkFindThingamabobsIds(b *testing.B) {
	b.StopTimer()
	lines := readLines("./inputs/gizmoIds.txt")
	b.StartTimer()

	for b.Loop() {
		dayfuncs.FindThingamabobsIds(lines)
	}

}
