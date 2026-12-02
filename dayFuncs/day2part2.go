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
	totalDistance := 0

	for _, waypoint := range program {
		waypointCounts[waypoint] += 1
	}

	remainingWaypoints := len(program)
	for waypoint, count := range waypointCounts {
		// substract 1 each time we move a step even if a step has 0 count
		if waypoint != 'r' {
			totalDistance--
		}
		totalDistance += count * 6
		remainingWaypoints -= count
		if remainingWaypoints < 1 {
			break
		}
	}

	return totalDistance
}
