package goReload

func Rep(saves []rune, newWords []string, count int) []rune {
    text := string(saves)
    
    // Parse text into tokens (words and newlines)
    tokens := []string{}
    currentWord := ""
    
    for _, r := range text {
        if r == ' ' || r == '\t' {
            if currentWord != "" {
                tokens = append(tokens, currentWord)
                currentWord = ""
            }
        } else if r == '\n' {
            if currentWord != "" {
                tokens = append(tokens, currentWord)
                currentWord = ""
            }
            tokens = append(tokens, "\n")
        } else {
            currentWord += string(r)
        }
    }
    if currentWord != "" {
        tokens = append(tokens, currentWord)
    }
    
    // Find the last 'count' WORDS (skip newlines when counting)
    wordIndices := []int{} // indices of actual words in tokens
    for i, token := range tokens {
        if token != "\n" {
            wordIndices = append(wordIndices, i)
        }
    }
    
    if count > len(wordIndices) {
        count = len(wordIndices)
    }
    
    // Get indices of words to replace
    replaceIndices := wordIndices[len(wordIndices)-count:]
    
    // Build result
    result := []rune{}
    newWordIdx := 0
    
    for i, token := range tokens {
        // Check if this token index is in replaceIndices
        shouldReplace := false
        for _, ri := range replaceIndices {
            if i == ri {
                shouldReplace = true
                break
            }
        }
        
        if shouldReplace {
            // Replace with new word
            if newWordIdx < len(newWords) {
                if len(result) > 0 && result[len(result)-1] != '\n' && result[len(result)-1] != ' ' {
                    result = append(result, ' ')
                }
                result = append(result, []rune(newWords[newWordIdx])...)
                newWordIdx++
            }
        } else {
            // Keep original token
            if token == "\n" {
                result = append(result, '\n')
            } else {
                if len(result) > 0 && result[len(result)-1] != '\n' && result[len(result)-1] != ' ' {
                    result = append(result, ' ')
                }
                result = append(result, []rune(token)...)
            }
        }
    }
    
    return result
}