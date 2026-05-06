package slow_and_fast_pointers

import (
	"fmt"
	slow_and_fast "golang-algo/algo/pointers/slow_and_fast_pointers"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRemoveDuplicates(t *testing.T) {
	testTable := []struct {
		input  []int
		output []int
		res    int
	}{
		{
			input:  []int{1, 1, 2},
			output: []int{1, 2},
			res:    2,
		},
		{
			input:  []int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4},
			output: []int{0, 1, 2, 3, 4},
			res:    5,
		},
		{
			input:  []int{1, 2, 3, 4, 5},
			output: []int{1, 2, 3, 4, 5},
			res:    5,
		},
		{
			input:  []int{1, 1, 1, 1},
			output: []int{1},
			res:    1,
		},
		{
			input:  []int{1},
			output: []int{1},
			res:    1,
		},
		{
			input:  []int{1, 1},
			output: []int{1},
			res:    1,
		},
		{
			input:  []int{1, 2},
			output: []int{1, 2},
			res:    2,
		},
		{
			input:  []int{-3, -3, -1, 0, 0, 1},
			output: []int{-3, -1, 0, 1},
			res:    4,
		},
		{
			input:  []int{1, 2, 3, 3, 3},
			output: []int{1, 2, 3},
			res:    3,
		},
		{
			input:  []int{1, 1, 1, 2, 3},
			output: []int{1, 2, 3},
			res:    3,
		},
	}

	for i, tt := range testTable {
		ttName := fmt.Sprintf("case %d", i)
		t.Run(ttName, func(t *testing.T) {
			out := slow_and_fast.RemoveDuplicates(tt.input)
			assert.Equal(t, tt.output, out)
			assert.Equal(t, tt.res, len(out))
		})
	}
}
