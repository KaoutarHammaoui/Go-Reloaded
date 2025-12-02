package goReload

import "strings"

// import "fmt"

func Clean(saves []rune) []rune  {
    s := string(saves)
    
    // Add space after punctuation if followed by quote or letter
    s = strings.ReplaceAll(s, ":'", ": '")
    s = strings.ReplaceAll(s, ",'", ", '")
    s = strings.ReplaceAll(s, "!'", "! '")
    s = strings.ReplaceAll(s, "?'", "? '")
    s = strings.ReplaceAll(s, ";'", "; '")
    
    return []rune(s)
}