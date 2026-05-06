package dynamic

import (
	"fmt"
	"golang-algo/algo/sliding_windows/dynamic_window"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLongestSubstring(t *testing.T) {
	testTable := []struct {
		input string
		res   string
	}{
		{
			input: "abcabcbb",
			res:   "abc",
		},
		{
			input: "bbbbb",
			res:   "b",
		},
		{
			input: "pwwkew",
			res:   "wke",
		},
		{
			input: "abcdef",
			res:   "abcdef",
		},
		{
			input: "a",
			res:   "a",
		},
		{
			input: "aa",
			res:   "a",
		},
		{
			input: "ab",
			res:   "ab",
		},
		{
			input: "abcdea",
			res:   "abcde",
		},
		{
			input: "a1b2a3",
			res:   "1b2a3",
		},
		{
			input: "абвабв",
			res:   "абв",
		},
		{
			input: "ааааа",
			res:   "а",
		},
		{
			input: "привет",
			res:   "привет",
		},
		{
			input: "абвгдеёжза",
			res:   "абвгдеёжз",
		},
		{
			input: "аббвгд",
			res:   "бвгд",
		},
		{
			input: "",
			res:   "",
		},
	}

	for i, tt := range testTable {
		testName := fmt.Sprintf("case %d", i)
		t.Run(testName, func(t *testing.T) {
			res := dynamic_window.LongestSubstringWithoutRepeatingCharacters(tt.input)
			assert.Equal(t, tt.res, res)
		})
	}
}
