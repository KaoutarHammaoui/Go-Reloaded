package goReload

import "strings"

func GetPrev(saves []rune, count int) []string {
    text := string(saves)
    words := strings.Fields(text) // you could use a regex split if you want punctuation separate
    if count > len(words) {
        count = len(words)
    }
    return words[len(words)-count:]
}
