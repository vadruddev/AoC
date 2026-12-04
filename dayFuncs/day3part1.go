package dayfuncs

func CountTreeSquares(treeMap [][]rune) int {
	treeSquares := 0
	treeCount := 0
	treeLocations := map[int]map[int]struct{}{}
	rowTrees := make(map[int][]int)
	for x, trees := range treeMap {
		linePoints := make([]int, 0)
		for y, tree := range trees {
			if tree == '#' {
				treeCount++
				linePoints = append(linePoints, y)
				rowTrees, ok := treeLocations[x]
				if ok {
					rowTrees[y] = struct{}{}
				} else {
					treeLocations[x] = make(map[int]struct{})
					treeLocations[x][y] = struct{}{}
				}
			}
		}
		rowTrees[x] = linePoints
	}

	for y, xs := range rowTrees {
		if len(xs) < 2 {
			continue
		}
		for i, x1 := range xs {
			for j := i + 1; j < len(xs); j++ {
				distance := xs[j] - x1
				_, bottomLeft := treeLocations[y+distance][x1]
				_, bottomRight := treeLocations[y+distance][xs[j]]

				if bottomLeft && bottomRight {
					treeSquares++
				}
			}
		}
	}

	return treeSquares
}
