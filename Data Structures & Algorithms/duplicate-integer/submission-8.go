func hasDuplicate(nums []int) bool {
    pM := make(map[int]bool)
	for _, n := range nums {
		if _, d := pM[n]; d {
			return true
		}

		pM[n] = false
	}

	return false
}
