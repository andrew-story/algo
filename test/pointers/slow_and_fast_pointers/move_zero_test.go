package slow_and_fast_pointers

import (
	"fmt"
	slow_and_fast "golang-algo/algo/pointers/slow_and_fast_pointers"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMoveZero(t *testing.T) {
	testTable := []struct {
		input []int
		res   []int
	}{
		{
			input: []int{0, 1, 0, 3, 12},
			res:   []int{1, 3, 12, 0, 0},
		},
		{
			input: []int{0, 0, 1},
			res:   []int{1, 0, 0},
		},
		{
			input: []int{0, 0, 0},
			res:   []int{0, 0, 0},
		},
		{
			input: []int{1, 2, 3},
			res:   []int{1, 2, 3},
		},
		{
			input: []int{0},
			res:   []int{0},
		},
		{
			input: []int{1},
			res:   []int{1},
		},
		{
			input: []int{1, 2, 3, 0, 0},
			res:   []int{1, 2, 3, 0, 0},
		},
		{
			input: []int{0, 0, 1, 2, 3},
			res:   []int{1, 2, 3, 0, 0},
		},
		{
			input: []int{0, 1, 0, 2, 0, 3},
			res:   []int{1, 2, 3, 0, 0, 0},
		},
		{
			input: []int{-1, 0, -3, 0, 2},
			res:   []int{-1, -3, 2, 0, 0},
		},
		{
			input: []int{1, 0, 3},
			res:   []int{1, 3, 0},
		},
	}

	for i, tt := range testTable {
		ttName := fmt.Sprintf("case %d", i)
		t.Run(ttName, func(t *testing.T) {
			res := slow_and_fast.MoveZero(tt.input)
			assert.Equal(t, tt.res, res)
		})
	}
}
