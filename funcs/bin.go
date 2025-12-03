package goReload

import (
	"strconv"
	// "strings"
	"unicode"
)

func Bin(pr string) string {
	strt := 0
	Isneg := false
	if pr[0] == '-' {
		strt = 1
		Isneg = true
		if len(pr) == 1 {
			return pr
		}
	}
	bn := 0
	for i := strt; i < len(pr); i++ {
		c := rune(pr[i])

		if unicode.IsLetter(c) || c > '1' {
			return pr
		}
		bn = bn * 2
		if c == '1' {
			bn += 1
		}
	}
	if Isneg {
		bn = -bn
	}
	return strconv.Itoa(bn)
}
