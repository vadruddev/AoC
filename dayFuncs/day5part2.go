package dayfuncs

func CountMicrowaveTimesForever(buttons []string) int {
	allPossibleTimes := map[int]struct{}{0: {}}

	possibleTimesByLevel := map[int]map[int]struct{}{}
	possibleTimesByLevel[0] = map[int]struct{}{}
	possibleTimesByLevel[0][0] = struct{}{}

	for i := 0; ; i++ {
		possibleTimesByLevel[i+1] = map[int]struct{}{}
		before := len(allPossibleTimes)
		for operand := range possibleTimesByLevel[i] {
			for _, button := range buttons {
				possibleTime := performOperation(operand, button)
				_, alreadyHadIt := allPossibleTimes[possibleTime]
				if possibleTime > 9999 || alreadyHadIt {
					continue
				}
				allPossibleTimes[possibleTime] = struct{}{}
				possibleTimesByLevel[i+1][possibleTime] = struct{}{}
			}
		}
		after := len(allPossibleTimes)
		if before == after {
			break
		}
	}

	totalSum := 0
	for possibleTime := range allPossibleTimes {
		totalSum += possibleTime
	}
	return totalSum
}
