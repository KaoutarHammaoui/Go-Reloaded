package goReload

import "strings"

func Rep(saves []rune, newWords []string, count int) []rune {
    text := string(saves)
    words := strings.Fields(text)
    if count > len(words) {
        count = len(words)
    }
    kept := words[:len(words)-count]
    result := append([]rune(strings.Join(kept, " ")), ' ')
    result = append(result, []rune(strings.Join(newWords, " "))...)
    result = append(result, ' ')
    return result
}
