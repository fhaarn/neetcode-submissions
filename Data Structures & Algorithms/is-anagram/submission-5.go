func isAnagram(s string, t string) bool {
	string1 := make(map[rune]int)
	mac:=0

	if(len(s)!=len(t)){
		return false
	}

	for _, value := range s {
        string1[value] += 1
    }

	for _, value := range t {
        if string1[value] > 0 {
			string1[value] -= 1
			mac++
		}else{
			return false
		}
    }

	return mac == len(s)
}
