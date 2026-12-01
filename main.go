package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	dayfuncs "github.com/vadruddev/AoC/dayFuncs"
)

func main() {
	fmt.Println(dayfuncs.FindGizmoIds(readLines("./inputs/gizmoIds.txt")))
}

func readLines(path string) []string {
	bytes, err := os.ReadFile(path)
	if err != nil {
		log.Panicf("Failed to read file: %v", err)
	}

	return strings.Split(strings.TrimSpace(string(bytes)), "\n")
}
