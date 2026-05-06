package fixed

import (
	"fmt"
	"golang-algo/algo/sliding_windows/fixed_window"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFixedWindowsAvg(t *testing.T) {
	testTable := []struct {
		input     []int
		windowLen int
		res       float64
	}{
		{
			input:     []int{1, 12, -5, -6, 50, 3},
			windowLen: 4,
			res:       12.75,
		},
		{
			input:     []int{5},
			windowLen: 1,
			res:       5.0,
		},
		{
			input:     []int{1, 2, 3, 4},
			windowLen: 4,
			res:       2.5,
		},
		{
			input:     []int{10, 9, 8, 1, 2, 3},
			windowLen: 3,
			res:       9.0,
		},
		{
			input:     []int{1, 2, 3, 8, 9, 10},
			windowLen: 3,
			res:       9.0,
		},
		{
			input:     []int{1, 2, 10, 10, 10, 1},
			windowLen: 3,
			res:       10.0,
		},
		{
			input:     []int{-3, -1, -2, -4},
			windowLen: 2,
			res:       -1.5,
		},
		{
			input:     []int{5, 5, 5, 5},
			windowLen: 2,
			res:       5.0,
		},
		{
			input:     []int{3, 1, 9, 2},
			windowLen: 1,
			res:       9.0,
		},
		{
			input:     []int{1, 2, 3, 4, 5},
			windowLen: 2,
			res:       4.5,
		},
	}

	for i, tt := range testTable {
		testName := fmt.Sprintf("case %d", i)
		t.Run(testName, func(t *testing.T) {
			res := fixed_window.MaxAvgSubarray(tt.input, tt.windowLen)
			assert.Equal(t, tt.res, res)
		})
	}
}
