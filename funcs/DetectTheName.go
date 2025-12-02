package goReload

import (
	"strings"
)

func Detect(flag, pr string) string {
	flag=strings.ToLower(strings.Trim(flag, "()"))
	switch flag {
	case "cap":
		return Cap(pr)
	case "up":
		return Up(pr)
	case "low":
		if len(pr) == 0 {
			return pr
		}
		return strings.ToLower(pr)
	case "bin":
		return Bin(pr)
	case "hex":
		return Hex(pr)
	}

	return pr
}
