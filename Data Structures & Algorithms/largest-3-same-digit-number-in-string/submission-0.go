func largestGoodInteger(num string) string {
	res := -1
	for i:=0 ; i < len(num)-2; i++ {
		if num[i] == num[i+1] && num[i] == num[i+2] {
			dig := int(num[i]-'0')
			if dig > res {
				res = dig
			}
		}
	}
	if res == -1 {
		return ""
	}
	return strings.Repeat(string(rune(res+'0')),3)
}
