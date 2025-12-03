package goReload

import (
	"strconv"
	"strings"
)

func Isvalid(pr []rune) (bool, string, int) {
	s := string(pr)
	s = strings.ReplaceAll(s, " ", "")

	name := s
	count := 1 // default count

	if strings.Contains(s, ",") {
		parts := strings.SplitN(s, ",", 2)
		name = parts[0] + ")"
		countStr := strings.TrimRight(parts[1], ")")
		c, err := strconv.Atoi(countStr)
		if err != nil {
			count = int(^uint(0) >> 1) // Maximum int value
		} else {
			count = c
		}
	}

	switch name {
	case "(cap)", "(bin)", "(hex)", "(low)", "(up)":
		return true, name, count
	default:
		return false, "", 0
	}
}
