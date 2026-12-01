func maxNumberOfBalloons(text string) int {
	hm := make(map[rune]int, 26)
	// directly count only distinct chars in the text given
	for _,c:= range text {
		 if c == 'b' || c == 'a' || c == 'l' || c == 'o' || c == 'n' {
			//count balon as we can divide l and o by 2
			hm[c]++
		}
	}
	if len(hm) < 5 {
		// if less than 5 chars means not a single balloon
		return 0
	}
	// divide l and o by 2 to remove double chars
	hm['l'] /= 2
	hm['o'] /= 2

	res := hm['b']
	// iterate over the map to find whether all letters present or only few are present 2x,3x
	for _, v:= range hm {
		if v < res {
			res = v
		}
	}
	return res
}