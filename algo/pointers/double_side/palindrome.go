package double_side

import (
	"strings"
	"unicode"
)

func IsPalindromeAdv(s string) bool {
	arr := []rune(strings.ToLower(s))
	l, r := 0, len(arr)-1

	for l < r {
		if unicode.IsSpace(arr[l]) || unicode.IsPunct(arr[l]) {
			l++
			continue
		}
		if unicode.IsSpace(arr[r]) || unicode.IsPunct(arr[r]) {
			r--
			continue
		}
		if arr[l] != arr[r] {
			return false
		}
		l++
		r--
	}

	return true
}

func IsPalindrome(arr []int) bool {
	if len(arr) < 1 {
		return false
	}

	l, r := 0, len(arr)-1
	for l < r {
		if arr[l] != arr[r] {
			return false
		}
		l++
		r--
	}
	return true
}

func ToDigits(num int) []int {
	out := []int{}

	if num < 0 {
		return out
	}

	for num > 0 {
		out = append(out, num%10)
		num /= 10
	}
	return out
}
