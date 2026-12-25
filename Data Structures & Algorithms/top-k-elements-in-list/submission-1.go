func topKFrequent(nums []int, k int) []int {
	m := map[int]int{}

	for i:= 0; i < len(nums); i++{
		m[nums[i]] = m[nums[i]] + 1 
	}

	keys := []int{}
	for num := range m {
		keys = append(keys, num)
	}

	slices.SortFunc(keys, func(a, b int) int {
		return m[b] - m[a]
	})

	result := []int{}

	for i:= 0; i < k; i++{
		result = append(result, keys[i])
	}
	return result
}
