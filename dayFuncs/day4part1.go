package dayfuncs

func CountFewestInstructions(barcodes []string) int {
	totalInstructions := 0
	for _, barcode := range barcodes {
		totalInstructions = totalInstructions + countBarcodeInstructionsV2(barcode)
	}
	return totalInstructions
}

func countBarcodeInstructionsV2(barcode string) int {
	uniqueLetters := make(map[rune]struct{})
	sequenceStart := 0
	sequenceEnd := 0

	for i, letter := range barcode {
		// Only start once the first letter is hit, ?s before that dont matter
		if sequenceStart == 0 {
			if letter != '?' {
				sequenceStart = i
				uniqueLetters[letter] = struct{}{}
			}
			continue
		}

		if letter == '?' {
			continue
		} else {
			sequenceEnd = i
		}
	}

	sequence := barcode[sequenceStart : sequenceEnd+1]

	// the absolute minimum possible is the number of unique letters
	absoluteMin := len(uniqueLetters)
	// the worst case is the entire sequence
	absoluteMax := len(sequence)

	// i is the size of the sequence we are checking if possible
	for i := absoluteMin; i < absoluteMax; i++ {
		optimizedSequence := make(map[int]rune, i)
		isSequencePossible := true

		for letterIndex, letter := range sequence {
			if letter == '?' {
				continue
			}

			// while index is lower than the len of the sequence, add letters to their spots
			if letterIndex < i {
				optimizedSequence[letterIndex] = letter
				continue
			} else {
				indexToCheck := (letterIndex - i) % i
				if slotLetter, ok := optimizedSequence[indexToCheck]; ok {
					if slotLetter != letter {
						isSequencePossible = false
						break
					}
				} else {
					optimizedSequence[indexToCheck] = letter
				}
			}
		}

		if isSequencePossible {
			return i
		}
	}

	return absoluteMax
}
