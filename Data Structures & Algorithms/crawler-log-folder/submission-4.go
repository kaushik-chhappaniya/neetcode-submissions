func minOperations(logs []string) int {
	res := 0
	for _, log := range logs {
		if log == "./" {
			continue
		}
		if log == "../" {
			if res > 0 {
				res--
			}
		} else {
			res++
		}
	}
	return res 
	}