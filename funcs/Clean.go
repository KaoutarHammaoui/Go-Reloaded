package goReload

import (
	"regexp"
	"strings"
	// "unicode"
)

func Clean(saves []rune) []rune {
	s := string(saves)
	s = strings.ReplaceAll(s, ",'", ", '")
	re := regexp.MustCompile(` +`)
	s = re.ReplaceAllString(s, " ")
	quote:=regexp.MustCompile(`'[^']*'`) //mTaching what's inside quotes
	sp:=regexp.MustCompile(`\s+`)//mtching spaces
	s=quote.ReplaceAllStringFunc(s, func(s string) string {
		ins:=s[1:len(s)-1]
		ins=strings.TrimSpace(ins)
		ins=sp.ReplaceAllString(ins," ")
		return "'"+ins+ "'"
	})
	s = strings.ReplaceAll(s, ", )", ",)")

	rows := []rune{}

	sl := []rune(s)
	res := []rune{}
	for i := 0; i < len(sl); i++ {
		c := sl[i]
		if c != '\n' {
			rows = append(rows, c)
			continue
		}
		if len(rows) > 0 {
			if len(res) > 0 {
				res = append(res, '\n')
			}
			res = append(res, rows...)
		}
		rows= []rune{}

	}
	if len(rows) > 0 {
		if len(res) > 0 {
			res = append(res, '\n')
		}
		res = append(res, rows...)
	}
	return res
}
