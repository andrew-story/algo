package hash_map

import (
	"fmt"
	"golang-algo/algo/hash_map"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestKeyValueValueKey(t *testing.T) {
	testTable := []struct {
		input string
		res   string
	}{
		{
			input: "babbcbc",
			res:   "bbbbcca",
		},
		{
			input: "trreee",
			res:   "eeerrt",
		},
		{
			input: "cccaaa",
			res:   "cccaaa",
		},
		{
			input: "aab",
			res:   "aab",
		},
		{
			input: "a",
			res:   "a",
		},
	}

	for i, tt := range testTable {
		ttName := fmt.Sprintf("case %d", i)
		t.Run(ttName, func(t *testing.T) {
			res := hash_map.KeyValueValueKey(tt.input)
			assert.Equal(t, tt.res, res)
		})
	}
}
