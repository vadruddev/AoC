package main

import (
	"testing"

	dayfuncs "github.com/vadruddev/AoC/dayFuncs"
)

func BenchmarkTest(b *testing.B) {
	b.StopTimer()
	trees := readBarcode("./inputs/barcodes.txt")
	b.StartTimer()

	for b.Loop() {
		dayfuncs.CountLongBarcode(trees)
	}
}
