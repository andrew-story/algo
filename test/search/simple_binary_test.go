package search

import (
	"fmt"
	"golang-algo/algo/search"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStringTransformer(t *testing.T) {
	testTable := []struct {
		arr    []int
		target int
		res    int
	}{
		{
			arr:    []int{1, 3, 5, 6, 10, 15},
			target: 10,
			res:    4,
		},
		{
			arr:    []int{1, 3, 5, 6, 10, 15},
			target: 1,
			res:    0,
		},
		{
			arr:    []int{1, 3, 5, 6, 10, 15},
			target: 15,
			res:    5,
		},
		{
			arr:    []int{1, 3, 5, 6, 10, 15},
			target: 0,
			res:    -1,
		},
		{
			arr:    []int{1, 3, 5, 6, 10, 15},
			target: 100,
			res:    -1,
		},
		{
			arr:    []int{1, 3, 5, 6, 10, 15},
			target: 7,
			res:    -1,
		},
		{
			arr:    []int{},
			target: 5,
			res:    -1,
		},
		{
			arr:    []int{42},
			target: 42,
			res:    0,
		},
		{
			arr:    []int{42},
			target: 7,
			res:    -1,
		},
		{
			arr:    []int{1, 2},
			target: 1,
			res:    0,
		},
		{
			arr:    []int{1, 2},
			target: 2,
			res:    1,
		},
		{
			arr:    []int{-10, -5, -1, 0, 3, 8},
			target: -5,
			res:    1,
		},
		{
			arr:    []int{-10, -5, -1, 0, 3, 8},
			target: -6,
			res:    -1,
		},
		{
			arr:    []int{-2, -1, 0, 1, 2},
			target: 0,
			res:    2,
		},
	}

	for i, tt := range testTable {
		ttName := fmt.Sprintf("case %d", i)
		t.Run(ttName, func(t *testing.T) {
			res := search.BinarySearch(tt.arr, tt.target)
			assert.Equal(t, tt.res, res)
		})
	}
}
