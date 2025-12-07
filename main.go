package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"unicode"

	goReload "goReload/funcs"
)

func Reload(in string, ou string) string {
	cntnt, err := os.ReadFile(in)
	if err != nil {
		return ""
	}

	cnt := []rune(string(cntnt))
	re := regexp.MustCompile(`[\t]+ | +`)
	cnt = []rune(re.ReplaceAllString(string(cnt), " "))
	prnthese := []rune{}
	saves := []rune{}
	recording := false

	for i := 0; i < len(cnt); i++ {
		c := cnt[i]
		// if (c=='\'') && (unicode.IsLetter(cnt[i-1])) && (unicode.IsLetter(cnt[i-1])) {
		// 	continue
		// }
		if (i > 0 && i < len(cnt)) && (cnt[i] == ' ') &&
			(i+1 < len(cnt)) && (cnt[i+1] == '.' || cnt[i+1] == ',' || cnt[i+1] == '!' ||
			cnt[i+1] == '?' || cnt[i+1] == ':' || cnt[i+1] == ';' ||
			cnt[i+1] == '\'' || cnt[i-1] == '\'') &&
			cnt[i-1] != '\n' {
			continue
		}

		// ponct handling
		if (i > 0 && i < len(cnt)) && (unicode.IsLetter(c) || unicode.IsDigit(c)) &&
			(cnt[i-1] == '.' || cnt[i-1] == ',' || cnt[i-1] == '!' || cnt[i-1] == '?' ||
				cnt[i-1] == ':' || cnt[i-1] == ';') &&
			cnt[i-1] != '\n' {
			saves = append(saves, ' ')
		}

				// strt f "("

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

		// end f ")"
		if c == ')' && recording {
			prnthese = append(prnthese, c)

			// check f flag is valid r not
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
		//instance f n
		if (c == 'A' || c == 'a') && (i == 0 || !unicode.IsLetter(cnt[i-1])) && i+2 < len(cnt) && cnt[i+1] == ' ' &&
			(cnt[i+2] == 'a' || cnt[i+2] == 'A' || cnt[i+2] == 'e' || cnt[i+2] == 'E' || cnt[i+2] == 'i' || cnt[i+2] == 'I' || cnt[i+2] == 'o' || cnt[i+2] == 'O' || cnt[i+2] == 'u' || cnt[i+2] == 'U' || cnt[i+2] == 'h' || cnt[i+2] == 'H') {
			saves = append(saves, 'n')
		}
	}
	// append ( f the file ended bt there is no  )
	if recording && len(prnthese) > 0 {
		saves = append(saves, prnthese...)
	}
	
	savestrimed := strings.ReplaceAll(string(saves), " , ", ", ")
	savestrimed = strings.ReplaceAll(savestrimed, "  ", " ")
	savesCorrected := goReload.Clean([]rune(savestrimed))

	os.WriteFile(ou, []byte(string(savesCorrected)), 0o644)
	return string(savesCorrected)
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("no enough args")
		return
	}
	in := os.Args[1]
	ou := os.Args[2]
	res := Reload(in, ou)
	fmt.Println(res)
}
