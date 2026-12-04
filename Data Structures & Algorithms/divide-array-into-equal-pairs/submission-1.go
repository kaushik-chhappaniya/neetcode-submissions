func divideArray(nums []int) bool {
	hm := make(map[int]int)
	for _, v:= range nums {
		// create hashmap of all nums in the given nums array
		hm[v]++
	}
	for _, v := range hm {
		// if any number is present odd times then the it'll form a pair with other number but the second condition as pair[0] == pair[1] become false
		if v%2 != 0 {
			return false
		}
	}
	return true
}