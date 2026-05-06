package hash_map

func CouldBePalindrome(s string) bool {
	tmp := make(map[rune]int)
	arr := []rune(s)
	notEvenAmount := 0

	for _, val := range arr {
		tmp[val]++
	}

	for _, val := range tmp {
		if val%2 != 0 {
			notEvenAmount++
		}
		if notEvenAmount == 2 {
			return false
		}
	}

	return true
}
