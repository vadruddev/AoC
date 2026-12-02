package dayfuncs

func CalculatePathDistance(program []rune) int {
	charToIndex := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	totalDistance := 0

	for _, targetChar := range program {
		currentIndex := totalDistance % 6
		destinationIndex := charToIndex[targetChar]
		difference := destinationIndex - currentIndex
		// if difference is less than 1 we must loop, add 6 steps
		if difference < 1 {
			difference += 6
		}
		totalDistance += difference
	}

	return totalDistance
}
