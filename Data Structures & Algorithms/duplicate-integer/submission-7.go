func hasDuplicate(nums []int) bool {
	checker := make(map[int]bool)
	index := 0
    for _, value := range nums {
		if value<0{
			index = value * -1
		}else{
			index = value + (1000000001)
		}
		fmt.Println(index,value)
        if !checker[index]{
			checker[index] = true
		}else{
			return true
		}
    }
	return false
}
