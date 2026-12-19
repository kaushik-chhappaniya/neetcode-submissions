func reverseParentheses(s string) string {
	str := []byte{}
	openId := []int{}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '(' {
			openId = append(openId, len(str))
		} else if c == ')' {
			l := openId[len(openId)-1]
			openId = openId[:len(openId)-1]
			for r := len(str)-1; l < r; l,r = l+1, r-1{
				str[l], str[r] = str[r], str[l]
			}
		} else {
			str = append(str, c)
		}
	}
	return string(str)
}