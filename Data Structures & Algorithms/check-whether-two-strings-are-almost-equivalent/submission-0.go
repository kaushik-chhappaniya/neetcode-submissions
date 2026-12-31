func checkAlmostEquivalent(word1 string, word2 string) bool {
	var diff [26]int
	for i := range word1 {
		diff[word1[i]-'a']++
		diff[word2[i]-'a']--
	}
	for _, x := range diff {
		if x < -3 || x > 3 {
			return false
		}
	}
	return true
}
