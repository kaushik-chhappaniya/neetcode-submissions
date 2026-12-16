func removeStars(s string) string {
	st := make([]string,0)
	for _, v := range s {
		if v == '*' {
			st = st[:len(st)-1]
		} else {
			st = append(st, string(v))
		}
	}
	return strings.Join(st,"")
}
