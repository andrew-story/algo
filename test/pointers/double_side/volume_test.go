package double_side

import (
	"fmt"
	"golang-algo/algo/pointers/double_side"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestVolumeCounter(t *testing.T) {
	testTable := []struct {
		input []int
		res   int
	}{
		{
			input: []int{1, 8, 6, 2, 5, 4, 8, 3, 7},
			res:   49,
		},
		{
			input: []int{1, 1},
			res:   1,
		},
	}

	for i, tt := range testTable {
		ttName := fmt.Sprintf("case %d", i)
		t.Run(ttName, func(t *testing.T) {
			res := double_side.FindTopVolume(tt.input)
			assert.Equal(t, tt.res, res)
		})
	}
}
