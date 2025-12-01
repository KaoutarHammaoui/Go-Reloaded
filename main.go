package main

import (
	"fmt"
	goReload "goReload/funcs"
	"os"
)

func Reload(in string, ou string) string {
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

			// check valid flag
			valid, flagName, count := goReload.Isvalid(prnthese)
			if valid {
				prevWords := goReload.GetPrev(saves, count)
				transformed := make([]string, len(prevWords))
				for i, w := range prevWords {
					transformed[i] = goReload.Detect(flagName, w)
				}
				saves = goReload.Rep(saves, transformed, count)
			} else {
				saves = append(saves, prnthese...)
			}

			// reset recording
			recording = false
			prnthese = []rune{}
			continue
		}

		// collecting inside parentheses
		if recording {
			prnthese = append(prnthese, c)
			continue
		}

		// normal text
		saves = append(saves, c)
	}

	// if file ended but parentheses were open, append them
	if recording && len(prnthese) > 0 {
		saves = append(saves, prnthese...)
	}

	os.WriteFile(ou, []byte(string(saves)), 0644)
	return string(saves)
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run main.go <input-file> <output-file>")
		return
	}
	in := os.Args[1]
	ou := os.Args[2]
	res := Reload(in, ou)
	fmt.Println(res)
}
