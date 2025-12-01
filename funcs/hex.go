package goReload

import "strconv"

func Hex(pr string) string {
	bn := 0
	for _, c := range pr {
		bn = bn * 16
		if c >= '0' && c <= '9' {
			c = c - '0'
		}
		if c >= 'A' && c <= 'F' {
			c = 10 + (c - 'A')
		}
		if c >= 'a' && c <= 'f' {
			c = 10 + (c - 'a')
		}
		bn += int(c)

	}
	return strconv.Itoa(bn)
}