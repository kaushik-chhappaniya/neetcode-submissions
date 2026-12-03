func heightChecker(heights []int) int {
	arr := make([]int, len(heights))
	count := 0
	copy(arr,heights)
    sort.Ints(heights)
	for i, v:= range arr {
		if v != heights[i] {
			count++
		}
	}
	return count
}