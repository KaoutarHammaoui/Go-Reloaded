package goReload
import (
	"strconv"
	// "strings"
	"unicode"
)
func Bin(pr string) string {
	bn := 0
	for _, c := range pr {
		if unicode.IsLetter(c) {
			return pr
		}
		bn = bn * 2
		if c == '1' {
			bn += 1
		}
	}
	return strconv.Itoa(bn)
}
