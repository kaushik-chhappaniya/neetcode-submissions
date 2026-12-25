func lengthOfLastWord(s string) int {
	if len(s) == 1 {
		return 1
	}
	c :=0
	for i:= len(s)-1; i >= 1; i-- {
		if string(s[i]) != " " {
			c++
			if string(s[i-1]) == " "{ 
				return c
			}
		}
	}
	return c
}
