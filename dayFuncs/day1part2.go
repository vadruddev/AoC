package dayfuncs

import (
	"log"
	"strconv"
)

func FindThingamabobsIds(ids []string) int {
	itemToCountMap := map[string]int{}
	countToIdsMap := map[int]map[string]struct{}{}
	countToIdsMap[1] = map[string]struct{}{}
	maxCount := 1

	for i, id := range ids {
		// First id logic always the same
		if i == 0 {
			itemToCountMap[id] = 1
			continue
		}

		if count, ok := itemToCountMap[id]; ok {
			newCount := count + 1
			itemToCountMap[id] = newCount
			if newCount > maxCount {
				maxCount = newCount
				countToIdsMap[newCount] = map[string]struct{}{}
			}
			// add id to new count bucket
			countToIdsMap[newCount][id] = struct{}{}
			// remove id from the previous count bucket
			delete(countToIdsMap[count], id)
		} else {
			itemToCountMap[id] = 1
			countToIdsMap[1][id] = struct{}{}
		}
	}

	leastIdsProduct := 1
	addedIds := 0

	for i := range ids {
		countIds := countToIdsMap[i+1]
		if len(countIds) == 0 {
			continue
		}

		for id := range countIds {
			parsedId := parseInt(id)
			leastIdsProduct *= parsedId
			addedIds++
			if addedIds == 3 {
				return leastIdsProduct
			}
		}
	}

	return -1
}

func parseInt(str string) int {
	val, err := strconv.Atoi(str)
	if err != nil {
		log.Panicf("Could not parse str %s as int. %v", str, err)
	}
	return val
}
