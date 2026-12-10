package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	dayfuncs "github.com/vadruddev/AoC/dayFuncs"
)

func main() {
	fmt.Println(dayfuncs.CountMicrowaveTimes(readButtons("./inputs/microwaveButtons.txt")))
}

func readButtons(path string) []string {
	bytes, err := os.ReadFile(path)
	if err != nil {
		log.Panicf("Failed to read file: %v", err)
	}

	return strings.Split(string(bytes), " ")
}

func readChars(path string) []rune {
	bytes, err := os.ReadFile(path)
	if err != nil {
		log.Panicf("Failed to read file: %v", err)
	}

	return []rune(strings.TrimSpace(string(bytes)))
}

func readBarcode(path string) string {
	bytes, err := os.ReadFile(path)
	if err != nil {
		log.Panicf("Failed to read file: %v", err)
	}

	return strings.ReplaceAll(strings.TrimSpace((string(bytes))), "\n", "")
}

func readTreeMap(path string) [][]rune {
	bytes, err := os.ReadFile(path)
	if err != nil {
		log.Panicf("Failed to read file: %v", err)
	}

	treeLines := strings.Split(strings.TrimSpace((string(bytes))), "\n")

	treeMap := make([][]rune, len(treeLines))
	for i, treeLine := range treeLines {
		treeMap[i] = []rune(treeLine)
	}
	return treeMap
}
