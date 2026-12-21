func minLength(s string) int {
	st := []byte(s)
	a := 0
	for i := 0; i < len(st); i++{
		st[a] = st[i]
		
		if a > 0 && ((st[a-1] == 'A' && st[a] == 'B') || (st[a-1] == 'C' && st[a] == 'D')){
			a--
		} else {
			a++
		}
	}
	return a
}
