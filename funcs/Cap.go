package goReload

import "strings"

func Cap(pr string) string {
	if len(pr) == 0 {
		return pr
	}
	return strings.ToUpper(pr[:1]) + pr[1:]
}
