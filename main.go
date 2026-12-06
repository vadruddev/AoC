package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	dayfuncs "github.com/vadruddev/AoC/dayFuncs"
)

func main() {
	fmt.Println(dayfuncs.CountWeirdTreeSquares(readTreeMap("./inputs/treesMap.txt")))
}

func readChars(path string) []rune {
	bytes, err := os.ReadFile(path)
	if err != nil {
		log.Panicf("Failed to read file: %v", err)
	}

	return []rune(strings.TrimSpace(string(bytes)))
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
