package goReload

import (
	"regexp"
	"strconv"
	"strings"
)

func Isvalid(pr []rune) (bool, string, int) {
	s := string(pr)
	s=strings.ToLower(s)
	s = strings.ReplaceAll(s, " ", "")
     re:=regexp.MustCompile(`^-?\d+$`)
	name := s
	count := 1 // default count

	if strings.Contains(s, ",")  {
		parts := strings.SplitN(s, ",", 2)
		name = parts[0] + ")"
		countStr := strings.TrimRight(parts[1], ")")
		
		if countStr == "" || !(re.MatchString(countStr)) ||(name=="(bin)") ||(name=="(hex)"){
			return false, "", 0
		}
		
		c, err := strconv.Atoi(countStr)
		if err != nil {
			count = int(^uint(0) >> 1) // max int value
		} else {
			if c < 0 {
				count = -c
			} else {
				count = c
			}


		}
		
	}

	switch name {
	case "(cap)", "(bin)", "(hex)", "(low)", "(up)":
		return true, name, count
	default:
		return false, "", 0
	}
}
