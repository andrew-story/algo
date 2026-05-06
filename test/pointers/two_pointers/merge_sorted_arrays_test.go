package two_pointers

import (
	"fmt"
	two_pointers "golang-algo/algo/pointers/two_pointers"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMergeSortedArrays(t *testing.T) {
	testTable := []struct {
		arr1 []int
		arr2 []int
		res  []int
	}{
		{
			arr1: []int{1, 2, 3},
			arr2: []int{2, 5, 6},
			res:  []int{1, 2, 2, 3, 5, 6},
		},
		{
			arr1: []int{1},
			arr2: []int{2},
			res:  []int{1, 2},
		},
		{
			arr1: []int{4, 5, 6},
			arr2: []int{1, 2, 3},
			res:  []int{1, 2, 3, 4, 5, 6},
		},
		{
			arr1: []int{1, 2, 3},
			arr2: []int{4, 5, 6},
			res:  []int{1, 2, 3, 4, 5, 6},
		},
		{
			arr1: []int{1, 1, 1},
			arr2: []int{1, 1, 1},
			res:  []int{1, 1, 1, 1, 1, 1},
		},
		{
			arr1: []int{1, 2, 3},
			arr2: []int{},
			res:  []int{1, 2, 3},
		},
		{
			arr1: []int{},
			arr2: []int{1, 2, 3},
			res:  []int{1, 2, 3},
		},
		{
			arr1: []int{-3, -1, 0},
			arr2: []int{-2, 0, 1},
			res:  []int{-3, -2, -1, 0, 0, 1},
		},
		{
			arr1: []int{1, 3, 5},
			arr2: []int{2, 4, 6},
			res:  []int{1, 2, 3, 4, 5, 6},
		},
	}

	for i, tt := range testTable {
		ttName := fmt.Sprintf("case %d", i)
		t.Run(ttName, func(t *testing.T) {
			res := two_pointers.MergeSortedArrays(tt.arr1, tt.arr2)
			assert.Equal(t, tt.res, res)
		})
	}
}
