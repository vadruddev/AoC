package dayfuncs

import "fmt"

func CountLongBarcode(barcode string) int {
	fmt.Println(barcode)
	uniqueLetters := map[rune]struct{}{}
	sequenceStart := 0
	sequenceEnd := 0

	// trim the damn ?s
	for i, letter := range barcode {
		// Only start once the first letter is hit, ?s before that dont matter
		if sequenceStart == 0 {
			if letter == '?' {
				continue
			}
			sequenceStart = i
			uniqueLetters[letter] = struct{}{}
		}

		if letter != '?' {
			uniqueLetters[letter] = struct{}{}
			sequenceEnd = i
		}
	}

	// if only ?s then min is 1
	if len(uniqueLetters) == 0 {
		return 1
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
