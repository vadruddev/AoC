package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	dayfuncs "github.com/vadruddev/AoC/dayFuncs"
)

func main() {
	fmt.Println(dayfuncs.CalculatePathDistance(readChars("./inputs/robotProgram.txt")))
}

func readChars(path string) []rune {
	bytes, err := os.ReadFile(path)
	if err != nil {
		log.Panicf("Failed to read file: %v", err)
	}

	return []rune(strings.TrimSpace(string(bytes)))
}
