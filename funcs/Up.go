package goReload

import "strings"

func Up(pr string) string {
	if len(pr) == 0 {
		return pr
	}
	return strings.ToUpper(pr)
}