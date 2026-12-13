func removeStars(s string) string {
	st := make([]byte, 0, len(s))
	for i:=0; i < len(s); i++ {
		if s[i] == '*' {
			st = st[:len(st)-1] 
		} else {
			st = append(st, s[i])
		}
	}
	return string(st)
}
