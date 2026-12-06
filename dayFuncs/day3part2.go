package dayfuncs

type TreePoint struct {
	y int
	x int
}

func CountWeirdTreeSquares(treeMap [][]rune) int {
	treeSquares := 0
	// Used for loop cap
	squareWidth := len(treeMap[0])
	// Used to check quickly if at tree exists at a point
	treeLocations := map[int]map[int]struct{}{}
	// Used to loop over all row trees
	rowTrees := make(map[int][]int)
	// Used to loop over all the points that have trees
	treePoints := make([]TreePoint, 0)

	for y, trees := range treeMap {
		linePoints := make([]int, 0)
		for x, tree := range trees {
			if tree == '#' {
				linePoints = append(linePoints, x)
				treePoints = append(treePoints, TreePoint{y, x})
				rowTrees, ok := treeLocations[y]
				if ok {
					rowTrees[x] = struct{}{}
				} else {
					treeLocations[y] = make(map[int]struct{})
					treeLocations[y][x] = struct{}{}
				}
			}
		}
		rowTrees[y] = linePoints
	}
	/*
	* A sqaure is made like this:
	* 1st points -> +y, +x -> 2nd point -> +x, -y -> 3rd point -> -y, -x -> 4th point
	* Totals:
	* 1 -> 2: +y, +x
	* 1 -> 3: +y+x, +x-y,
	* 1 -> 4: +x, +y
	 */

	// Loop over all trees
	for _, treePoint := range treePoints {
		// Loop over all the rows of and beyond current treepoint (i is the current row)
		for i := treePoint.y; i < squareWidth; i++ {
			// Loop over all the trees on current row
			for _, rowTree := range rowTrees[i] {
				// dont check any squares where x isnt the top left
				if rowTree <= treePoint.x {
					continue
				}
				xdistance := rowTree - treePoint.x
				ydistance := i - treePoint.y
				// cant complete the weird squares in these cases because of math reasons
				if treePoint.x-ydistance < 0 || treePoint.y+xdistance >= squareWidth {
					continue
				}

				_, bottomRight := treeLocations[treePoint.y+ydistance+xdistance][treePoint.x+xdistance-ydistance]
				_, bottomLeft := treeLocations[treePoint.y+xdistance][treePoint.x-ydistance]

				if bottomLeft && bottomRight {
					treeSquares++
				}
			}
		}
	}

	return treeSquares
}
