package goReload

import "strings"

// import "fmt"

func Clean(saves []rune) []rune {
	s := string(saves)

	// Add space after punctuation if followed by quote or letter
	s = strings.ReplaceAll(s, ":'", ": '")
	s = strings.ReplaceAll(s, ",'", ", '")
	s = strings.ReplaceAll(s, "!'", "! '")
	s = strings.ReplaceAll(s, "?'", "? '")
	s = strings.ReplaceAll(s, ";'", "; '")
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c == 'A') && (s[i+1] == ' ') && (s[i+2] == 'a' || s[i+2] == 'A' || s[i+2] == 'e' || s[i+2] == 'E' || s[i+2] == 'i' || s[i+2] == 'I' || s[i+2] == 'o' || s[i+2] == 'O' || s[i+2] == 'u' || s[i+2] == 'U' || s[i+2] == 'h' || s[i+2] == 'H') {
           	s = strings.ReplaceAll(s, "A", "An")
        }
        if (c == 'a') && (s[i+1] == ' ') && (s[i+2] == 'a' || s[i+2] == 'A' || s[i+2] == 'e' || s[i+2] == 'E' || s[i+2] == 'i' || s[i+2] == 'I' || s[i+2] == 'o' || s[i+2] == 'O' || s[i+2] == 'u' || s[i+2] == 'U' || s[i+2] == 'h' || s[i+2] == 'H') {
           	s = strings.ReplaceAll(s, "a", "an")
        }
	}
	return []rune(s)
}
