package fixed

import (
	"fmt"
	"golang-algo/algo/sliding_windows/fixed_window"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFixedWindowsSum(t *testing.T) {
	testTable := []struct {
		input     []int
		windowLen int
		res       int
	}{
		{
			input:     []int{1, 12, -5, -6, 50, 3},
			windowLen: 4,
			res:       51,
		},
		{
			input:     []int{5},
			windowLen: 1,
			res:       5,
		},
		{
			input:     []int{10, 9, 8, 1, 2, 3},
			windowLen: 3,
			res:       27,
		},
		{
			input:     []int{1, 2, 3, 8, 9, 10},
			windowLen: 3,
			res:       27,
		},
		{
			input:     []int{1, 2, 10, 10, 10, 1},
			windowLen: 3,
			res:       30,
		},
		{
			input:     []int{-3, -1, -2, -4},
			windowLen: 2,
			res:       -3,
		},
		{
			input:     []int{5, 5, 5, 5},
			windowLen: 2,
			res:       10,
		},
		{
			input:     []int{3, 1, 9, 2},
			windowLen: 1,
			res:       9,
		},
		{
			input:     []int{1, 2, 3, 4},
			windowLen: 4,
			res:       10,
		},
		{
			input:     []int{1, 2},
			windowLen: 5,
			res:       3,
		},
	}

	for i, tt := range testTable {
		testName := fmt.Sprintf("case %d", i)
		t.Run(testName, func(t *testing.T) {
			res := fixed_window.MaxSumSubarray(tt.input, tt.windowLen)
			assert.Equal(t, tt.res, res)
		})
	}
}
