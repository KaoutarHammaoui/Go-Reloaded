package goReload

import (
	"regexp"
	"strings"
	"unicode"
)

func Clean(saves []rune) []rune {
	s := string(saves)

	// Add space after punct f followed by ' r letter
	s = strings.ReplaceAll(s, ":'", ": '")
	s = strings.ReplaceAll(s, ",'", ", '")
	s = strings.ReplaceAll(s, "!'", "! '")
	s = strings.ReplaceAll(s, "?'", "? '")
	s = strings.ReplaceAll(s, ";'", "; '")
	re := regexp.MustCompile(` +`)
	s = re.ReplaceAllString(s, " ")
	sl := []rune(s)
	res:=[]rune{}
	for i := 0; i < len(sl); i++ {
		c := sl[i]
		res = append(res, c)
		 if (c == 'A' || c == 'a')&&(i==0 || !unicode.IsLetter(sl[i-1]))  && i+2 < len(sl) && sl[i+1]==' ' &&
		  (sl[i+2] == 'a' || sl[i+2] == 'A' || sl[i+2] == 'e' || sl[i+2] == 'E' || sl[i+2] == 'i' || sl[i+2] == 'I' || sl[i+2] == 'o' || sl[i+2] == 'O' || sl[i+2] == 'u'|| sl[i+2] == 'U' || sl[i+2] == 'h' || sl[i+2] == 'H') {
			res = append(res, 'n')
		}
		
	}	
	return res 
}
