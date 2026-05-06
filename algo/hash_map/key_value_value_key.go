package hash_map

import (
	"strings"
)

func KeyValueValueKey(s string) string {
	tmp := make(map[rune]int)
	arr := []rune(s)

	for _, val := range arr {
		tmp[val]++
	}

	freqArr := make([][]rune, len(arr)+1)
	for key, val := range tmp {
		freqArr[val] = append(freqArr[val], key)
	}

	res := strings.Builder{}
	for freq := len(freqArr) - 1; freq > 0; freq-- {
		for _, val := range freqArr[freq] {
			for i := 0; i < freq; i++ {
				res.WriteRune(val)
			}
		}
	}
	return res.String()
}
