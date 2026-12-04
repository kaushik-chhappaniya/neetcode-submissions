func countCharacters(words []string, chars string) int {
	hm := make(map[rune]int)
	for _, c := range chars {
		hm[c]++
	}
	res := 0
	for _, w := range words {
		curWord := make(map[rune]int)
		good := true
		for _, c := range w {
			curWord[c]++ 
			if curWord[c] > hm[c] {
				good = false
				break
			}
		}
		if good {
			res += len(w)
		}
	}
	return res
}