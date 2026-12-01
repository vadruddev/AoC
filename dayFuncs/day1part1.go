package dayfuncs

func FindGizmoIds(ids []string) map[string]struct{} {
	itemToCountMap := map[string]int{}
	countToIdsMap := map[int][]string{}
	maxCount := 1

	for i, id := range ids {
		// First id logic always the same
		if i == 0 {
			countToIdsMap[1] = []string{id}
			itemToCountMap[id] = 1
			continue
		}

		if count, ok := itemToCountMap[id]; ok {
			newCount := count + 1
			itemToCountMap[id] = newCount
			countToIdsMap[newCount] = append(countToIdsMap[newCount], id)
			if newCount > maxCount {
				maxCount = newCount
			}
		} else {
			itemToCountMap[id] = 1
			countToIdsMap[1] = append(countToIdsMap[1], id)
		}
	}

	topIds := make(map[string]struct{})
	addedIds := 0

	for i := 0; i < maxCount; i++ {
		for _, id := range countToIdsMap[maxCount-i] {
			if _, ok := topIds[id]; !ok {
				topIds[id] = struct{}{}
				addedIds++
				if addedIds == 3 {
					return topIds
				}
			}
		}
	}

	return nil
}
