package goReload

import (
	// "strings"
	"strings"
	"unicode"
)

func Cap(pr string) string {
    if len(pr) == 0 {
        return pr
    }
   pr=strings.ToLower(pr)
    // Convert to runes to handle multi-byte characters correctly
    runes := []rune(pr)
    if len(runes) == 0 {
        return pr
    }
    
    // Capitalize first rune, keep rest as-is
    runes[0] = unicode.ToUpper(runes[0])
    return string(runes)
}