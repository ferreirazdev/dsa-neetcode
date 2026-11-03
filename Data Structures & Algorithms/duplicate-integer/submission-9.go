func hasDuplicate(nums []int) bool {
	// [1, 2, 3, 3]
	// 1: 0, 2: 1, 3: 2
	// [3] -> true

	pm := make(map[int]int)

	for i, num := range nums {
		if _, exists := pm[num]; exists {
			return true
		}

		pm[num] = i
	}

	return false
}
