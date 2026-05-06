package slow_and_fast_pointers

import (
	"fmt"
	slow_and_fast "golang-algo/algo/pointers/slow_and_fast_pointers"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStringTransformer(t *testing.T) {
	testTable := []struct {
		input string
		res   string
	}{
		{
			input: "A2B11C4",
			res:   "AABBBBBBBBBBBCCCC",
		},
	}

	for i, tt := range testTable {
		ttName := fmt.Sprintf("case %d", i)
		t.Run(ttName, func(t *testing.T) {
			res := slow_and_fast.TransformString(tt.input)
			assert.Equal(t, tt.res, res)
		})
	}
}
