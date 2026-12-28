func minOperations(logs []string) int {
r := 0
	for _, log := range logs {
		if log == "./" {
			continue
		}
		if log == "../" {
			if r > 0 {
				r--
			}
		} else {
			r++
		}
	}
	return r	 
}
