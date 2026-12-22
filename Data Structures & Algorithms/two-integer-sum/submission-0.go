func twoSum(nums []int, target int) []int {
	sum := make(map[int]int)
    
	for index, values := range nums{
		if _, exists := sum[values]; exists {
			return []int{sum[values], index}
		}
		sum[target - values] = index
	}
	return []int{}
}