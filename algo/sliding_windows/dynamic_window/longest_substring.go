package dynamic_window

func LongestSubstringWithoutRepeatingCharacters(s string) string {
	arr := []rune(s)
	slow, fast := 0, 0
	start, maxLen := 0, 0

	for len(arr) > fast {
		i := slow
		for i < fast {
			if arr[i] == arr[fast] {
				slow = i + 1
				break
			}
			i++
		}

		if fast-slow+1 > maxLen {
			maxLen = fast - slow + 1
			start = slow
		}

		fast++
	}
	return string(arr[start : start+maxLen])
}
