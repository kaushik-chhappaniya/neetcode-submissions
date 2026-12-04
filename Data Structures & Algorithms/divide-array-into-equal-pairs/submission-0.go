func divideArray(nums []int) bool {
	hm := make(map[int]int)
	for _, v:= range nums {
		hm[v]++
	}
	for _, v := range hm {
		if v%2 != 0 {
			return false
		}
	}
	return true
}