func isAnagram(s string, t string) bool {
	string1 := make(map[rune]int)

	if(len(s)!=len(t)){
		return false
	}

	for _, value := range s {
        string1[value] += 1
    }

	for _, value := range t {
        if string1[value] > 0 {
			string1[value] -= 1
		}else{
			return false
		}
    }

	return true
}
