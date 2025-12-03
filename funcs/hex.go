package goReload

import "strconv"

func Hex(pr string) string {
	if len(pr)==0{
		return pr
	}
	isNeg:=false
	strt:=0
	if pr[0]=='-'{
		isNeg=true
		strt=1
		if len(pr)==1{
			return pr
		}
	}
	bn := 0
	for i :=strt; i < len(pr); i++  {
		c:=rune(pr[i])
		bn = bn * 16
		  
        if c >= '0' && c <= '9' {
            bn += int(c - '0')
        } else if c >= 'A' && c <= 'F' {
            bn += 10 + int(c - 'A')
        } else if c >= 'a' && c <= 'f' {
            bn += 10 + int(c - 'a')
        } else {
            // Invalid character, return original
            return pr
        }
    }
    
    if isNeg {
        bn = -bn
    
	}
	return strconv.Itoa(bn)
}