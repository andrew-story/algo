package hash_map

import (
	"fmt"
	"golang-algo/algo/hash_map"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCouldBePalindrome(t *testing.T) {
	testTable := []struct {
		input string
		res   bool
	}{
		{
			input: "racecar",
			res:   true,
		},
		{
			input: "aab",
			res:   true,
		},
		{
			input: "abc",
			res:   false,
		},
		{
			input: "aabb",
			res:   true,
		},
		{
			input: "aaabbb",
			res:   false,
		},
		{
			input: "a",
			res:   true,
		},
		{
			input: "",
			res:   true,
		},
		{
			input: "aa",
			res:   true,
		},
		{
			input: "ab",
			res:   false,
		},
		{
			input: "шалаш",
			res:   true,
		},
		{
			input: "ааб",
			res:   true,
		},
		{
			input: "абв",
			res:   false,
		},
		{
			input: "ааббвв",
			res:   true,
		},
		{
			input: "ааабббв",
			res:   false,
		},
		{
			input: "казак",
			res:   true,
		},
		{
			input: "привет",
			res:   false,
		},
	}

	for i, tt := range testTable {
		ttName := fmt.Sprintf("case %d", i)
		t.Run(ttName, func(t *testing.T) {
			res := hash_map.CouldBePalindrome(tt.input)
			assert.Equal(t, tt.res, res)
		})
	}
}
