package double_side

import (
	"fmt"
	"golang-algo/algo/pointers/double_side"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTwoSumHashMap(t *testing.T) {

	testTable := []struct {
		input  []int
		target int
		res    []int
	}{
		{
			input:  []int{2, 7, 11, 15},
			target: 9,
			res:    []int{0, 1},
		},
		{
			input:  []int{2, 3, 4},
			target: 6,
			res:    []int{0, 2},
		},
		{
			input:  []int{5, 1, 3, 2},
			target: 4,
			res:    []int{1, 2},
		},
		{
			input:  []int{10, 3, 7, 1},
			target: 10,
			res:    []int{1, 2},
		},
		{
			input:  []int{4, 1, 9, 3},
			target: 13,
			res:    []int{0, 2},
		},
		{
			input:  []int{3, 3},
			target: 6,
			res:    []int{0, 1},
		},
		{
			input:  []int{1, 3, 3, 4},
			target: 6,
			res:    []int{1, 2},
		},
		{
			input:  []int{-3, 4, 1, 2},
			target: 1,
			res:    []int{0, 1},
		},
		{
			input:  []int{-1, -2, -3, -4},
			target: -6,
			res:    []int{1, 3},
		},
		{
			input:  []int{0, 4, 3, 0},
			target: 0,
			res:    []int{0, 3},
		},
		{
			input:  []int{1000000, 500, 999500, 1},
			target: 1000000,
			res:    []int{1, 2},
		},
	}

	for i, tt := range testTable {
		testName := fmt.Sprintf("case %d", i)
		t.Run(testName, func(t *testing.T) {
			res := double_side.TwoSumMap(tt.input, tt.target)
			assert.Equal(t, tt.res, res)
		})
	}
}

func TestTwoSumPointers(t *testing.T) {

	testTable := []struct {
		input  []int
		target int
		res    []int
	}{
		{
			input:  []int{2, 7, 11, 15},
			target: 9,
			res:    []int{0, 1},
		},
		{
			input:  []int{2, 3, 4},
			target: 6,
			res:    []int{0, 2},
		},
		{
			input:  []int{3, 3},
			target: 6,
			res:    []int{0, 1},
		},
		{
			input:  []int{1, 3, 3, 4},
			target: 6,
			res:    []int{1, 2},
		},
		{
			input:  []int{-4, -3, -1, 2},
			target: -1,
			res:    []int{1, 3},
		},
		{
			input:  []int{-4, -3, -2, -1},
			target: -6,
			res:    []int{0, 2},
		},
		{
			input:  []int{0, 0, 3, 4},
			target: 0,
			res:    []int{0, 1},
		},
		{
			input:  []int{500, 999500, 999999, 1000000},
			target: 1000000,
			res:    []int{0, 1},
		},
		{
			input:  []int{1, 5, 8, 9},
			target: 10,
			res:    []int{0, 3},
		},
	}

	for i, tt := range testTable {
		testName := fmt.Sprintf("case %d", i)
		t.Run(testName, func(t *testing.T) {
			res := double_side.TwoSumPointers(tt.input, tt.target)
			assert.Equal(t, tt.res, res)
		})
	}
}
