package double_side

import (
	"fmt"
	"golang-algo/algo/pointers/double_side"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAdvPalindromeString(t *testing.T) {
	testTable := []struct {
		input string
		res   bool
	}{
		{"A man, a plan, a canal: Panama", true},
		{"race a car", false},
		{"А роза упала на лапу Азора", true},
		{"Лёша на полке клопа нашёл", true},
		{"Hello world", false},
	}

	for i, tt := range testTable {
		ttName := fmt.Sprintf("case %d", i)
		t.Run(ttName, func(t *testing.T) {
			res := double_side.IsPalindromeAdv(tt.input)
			assert.Equal(t, tt.res, res)
		})
	}
}

func TestPalindromeInt(t *testing.T) {
	testTable := []struct {
		input int
		res   bool
	}{
		{121, true},
		{-121, false},
		{10, false},
		{89198, true},
		{1, true},
		{22, true},
	}

	for i, tt := range testTable {
		ttName := fmt.Sprintf("case %d", i)
		t.Run(ttName, func(t *testing.T) {
			arr := double_side.ToDigits(tt.input)
			res := double_side.IsPalindrome(arr)
			assert.Equal(t, tt.res, res)
		})
	}
}

func TestPalindromeString(t *testing.T) {
	testTable := []struct {
		input string
		res   bool
	}{
		{"121", true},
		{"-121", false},
		{"10", false},
		{"89198", true},
		{"1", true},
		{"22", true},
	}

	for i, tt := range testTable {
		ttName := fmt.Sprintf("case %d", i)
		t.Run(ttName, func(t *testing.T) {
			raw := []byte(tt.input)
			arr := make([]int, 0, len(raw))
			for _, val := range raw {
				arr = append(arr, int(val))
			}
			res := double_side.IsPalindrome(arr)
			assert.Equal(t, tt.res, res)
		})
	}
}
