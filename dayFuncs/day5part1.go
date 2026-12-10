package dayfuncs

import (
	"log"
	"math"
	"strconv"
	"strings"
)

func CountMicrowaveTimes(buttons []string) int {
	allPossibleTimes := map[int]struct{}{0: {}}

	possibleTimesByLevel := map[int]map[int]struct{}{}
	possibleTimesByLevel[0] = map[int]struct{}{}
	possibleTimesByLevel[0][0] = struct{}{}

	for i := 0; i < 3; i++ {
		possibleTimesByLevel[i+1] = map[int]struct{}{}
		for operand := range possibleTimesByLevel[i] {
			for _, button := range buttons {
				possibleTime := performOperation(operand, button)
				allPossibleTimes[possibleTime] = struct{}{}
				possibleTimesByLevel[i+1][possibleTime] = struct{}{}
			}
		}
	}

	totalSum := 0
	for possibleTime := range allPossibleTimes {
		totalSum += possibleTime
	}
	return totalSum
}

func performOperation(operand int, button string) int {
	if strings.Contains(button, "/") {
		divisor := convertStringToNum(string(button[2]))
		return divideBy(operand, divisor)
	}

	if strings.Contains(button, "*") {
		multiplier := convertStringToNum(string(button[2]))
		return multiplyBy(operand, multiplier)
	}

	if strings.Contains(button, "oct") {
		return convertToNumberBase(operand, 8)
	}

	if strings.Contains(button, "->") {
		return replaceNumbersBy(operand, button)
	}

	if strings.Contains(button, "bksp") {
		return bksp(operand)
	}

	addition := convertStringToNum(string(button[1]))
	return addDigit(operand, addition)
}

// [/A]
func divideBy(operand int, divisor int) int {
	return int(operand / divisor)
}

// [*A]
func multiplyBy(operand int, multiplier int) int {
	return operand * multiplier
}

// [A]
func addDigit(operand int, addition int) int {
	return operand*10 + addition
}

// [oct]
func convertToNumberBase(operand int, numberBase int) int {
	if operand < numberBase {
		return operand
	}

	var digits []int
	// Naming things is hard
	runningQuotient := operand
	for {
		quotient, remainder := divideWithRemainder(runningQuotient, numberBase)
		if quotient >= numberBase {
			digits = append(digits, remainder)
			runningQuotient = quotient
		} else {
			digits = append(digits, remainder, quotient)
			break
		}
	}
	converted := 0
	for i, digit := range digits {
		converted += digit * int(math.Pow10(i))
	}
	return converted
}

func divideWithRemainder(operand int, divisor int) (quotient, remainder int) {
	return int(operand / divisor), operand % divisor
}

// [A->B]
func replaceNumbersBy(operand int, replaceString string) int {
	targetNum := string(replaceString[1])
	replacementNum := string(replaceString[4])

	newNumString := strings.ReplaceAll(strconv.Itoa(operand), targetNum, replacementNum)
	newNum := convertStringToNum(newNumString)

	return newNum
}

// [bksp]
func bksp(operand int) int {
	if operand < 10 {
		return 0
	}

	return int(operand / 10)
}

func convertStringToNum(numString string) int {
	num, err := strconv.Atoi(numString)
	if err != nil {
		log.Panicf("Failed to read convert string to num: %v", err)
	}
	return num
}
