func sortLetters(word string) string {
	letters := []byte(word)
	slices.Sort(letters)
	return string(letters)
}

func groupAnagrams(strs []string) [][]string {
	result := [][]string{}
	groups := map[string][]string{}

	for i:=0; i<len(strs); i++{
		key := sortLetters(strs[i])
		groups[key] = append(groups[key], strs[i])
	}

	for _,group := range groups{
		result = append(result, group)
	}
	return result
}
