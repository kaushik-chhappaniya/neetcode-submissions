func destCity(paths [][]string) string {
	hm := make(map[string]string)

	for _, v := range paths {
		hm[v[0]] = v[1]
	}
	start := paths[0][0]
	for {
		if next, ok := hm[start]; ok {
			start = next
		} else {
			break
		}
	}
	return start
}