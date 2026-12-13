func removeStars(s string) string {
	var st []rune //create stack of runes
	var res string
	for _, v := range s {
		// if char is * then remove last element if exists
		if v == '*'{
			if len(st) >= 0 {
				st = st[:len(st)-1]
			}
		} else { // else append char to stack
			st = append(st, v)
		}
	}
	for _, v := range st {
		res += string(v)
	} 
	return res
}
