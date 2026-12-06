func findDuplicates(nums []int) []int {
	arr := []int{}
	for _, num := range nums {
		id := abs(num) - 1
		if nums[id] < 0 {
			arr = append(arr, abs(num))
		}
		nums[id] = -nums[id]
	}
	return arr
}

func abs(i int) int{
	if i < 0 {
		return -i
	}
	return i
}
