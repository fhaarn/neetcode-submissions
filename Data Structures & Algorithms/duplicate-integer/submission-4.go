func hasDuplicate(nums []int) bool {
	dupee := false
	checker := make(map[int]bool)
	index := 0
    for idx, value := range nums {
		if value<0{
			index = value * -1
		}else{
			index = value + (1000000001)
		}
		fmt.Println(index,value)
        if !checker[index]{
			checker[index] = true
		}else{
			dupee = true
			fmt.Print(idx, value, index, checker[index])
			break
		}
    }
	return dupee
}
