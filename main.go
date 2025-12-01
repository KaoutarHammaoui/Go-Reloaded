package main

import (
	"fmt"
	"os"
	"strings"
)

func Isvalid(pr []rune) bool {
	s := string(pr)
	s = strings.ReplaceAll(s," ","") 

	// extract name without the number
	// example: "(low, 3)" → "(low)"
	name := s

	if strings.Contains(s, ",") {
		beforeComma := strings.SplitN(s, ",", 2)[0]
		name = beforeComma + ")"
	}

	switch name {
	case "(cap)", "(bin)", "(hex)", "(low)", "(up)":
		return true
	default:
		return false
	}
}

func Reload(in string, ou string) string {
	flags := []string{}
	cntnt, err := os.ReadFile(in)
	if err != nil {
		return ""
	}

	cnt := []rune(string(cntnt))
	prnthese := []rune{}
	saves := []rune{}
	recording := false

	for i := 0; i < len(cnt); i++ {
		c := cnt[i]

		// START OF "("
		if c == '(' {

			// If already recording, dump previous to saves (NOT flags)
			if recording {
				saves = append(saves, prnthese...)
				prnthese = []rune{}
			}

			recording = true
			prnthese = append(prnthese, c)
			continue
		}

		// END OF ")"
		if c == ')' && recording {
			prnthese = append(prnthese, c)

			// VALID FLAG → add ONLY to flags, NEVER to saves
			if Isvalid(prnthese) {
				flags = append(flags, string(prnthese))
			} else {
				// NOT a flag → it belongs to saves
				saves = append(saves, prnthese...)
			}

			// reset
			recording = false
			prnthese = []rune{}
			continue
		}

		// collecting inside (...)
		if recording {
			prnthese = append(prnthese, c)
			continue
		}

		// normal text
		saves = append(saves, c)
	}

	// if file ended but parentheses were open, dump to saves
	if recording && len(prnthese) > 0 {
		saves = append(saves, prnthese...)
	}

	os.WriteFile(ou, []byte(string(saves)), 0644)
	return string(saves)
}

func main() {
	in := os.Args[1]
	ou := os.Args[2]
	res := Reload(in, ou)
	fmt.Println(res)
}
