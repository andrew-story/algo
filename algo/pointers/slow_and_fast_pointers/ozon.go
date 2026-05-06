package slow_and_fast

import (
	"strconv"
	"strings"
	"unicode"
)

// input A2B11С3
// output AABBBBBBBBBBBCCC
func TransformString(input string) string {
	out := strings.Builder{}
	arr := []rune(input)
	currentLetter := ""
	amountString := ""

	for _, val := range arr {

		if unicode.IsDigit(val) {
			amountString += string(val)
		}

		if unicode.IsLetter(val) {
			if currentLetter != "" {
				amount, _ := strconv.Atoi(amountString)
				for range amount {
					out.WriteString(currentLetter)
				}
				amountString = ""
			}
			currentLetter = string(val)
		}
	}

	if amountString != "" {
		amount, _ := strconv.Atoi(amountString)
		for range amount {
			out.WriteString(currentLetter)
		}
	}

	return out.String()
}
