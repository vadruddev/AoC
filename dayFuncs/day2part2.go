package dayfuncs

func CalculateMaxDistance(program []rune) int {
	// Initialize waypoint counts in the max distance order r,v,b,g,y,o
	waypointCounts := map[rune]int{
		'r': 0,
		'v': 0,
		'b': 0,
		'g': 0,
		'y': 0,
		'o': 0,
	}
	minIndex := 6
	totalDistance := 0
	for _, waypoint := range program {
		waypointCounts[waypoint] += 1
	}

	// red is 6 because its the highest first distance
	charToIndex := map[rune]int{
		'r': 6,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	for waypoint, count := range waypointCounts {
		if charToIndex[waypoint] < minIndex && count > 0 {
			minIndex = charToIndex[waypoint]
		}
		totalDistance += count * 6
	}

	return totalDistance + minIndex - 6
}
