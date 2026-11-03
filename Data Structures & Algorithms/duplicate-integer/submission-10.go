func hasDuplicate(nums []int) bool {
	pm := make(map[int]int)

	for i, num := range nums {
		if _, exists := pm[num]; exists {
			return true
		}

		pm[num] = i
	}

	return false
}
