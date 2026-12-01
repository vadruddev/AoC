package main

import (
	"fmt"
	"os"
	"strings"

	dayfuncs "github.com/vadruddev/AoC/dayFuncs"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func main() {
	dat, err := os.ReadFile("./inputs/gizmoIds.txt")
	check(err)

	ids := strings.Split(string(dat), "\n")

	fmt.Println(dayfuncs.FindThingamabobsIds(ids))
}
