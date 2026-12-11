func calPoints(operations []string) int {
	var arr []int
	res :=0
	for _, v := range operations {
		n := len(arr)
		switch string(v) {
			case "+":
				// add
				arr = append(arr, arr[n-1] + arr[n-2])
				// res += arr[n-1]
			case "D":
				// Double
				arr = append(arr, 2*arr[n-1])
				// res += arr[n-1]
			case "C":
				// Cancel
				// res -= arr[n-1]
				arr = arr[:n-1]
			default:
				val, _ := strconv.Atoi(v)
				arr = append(arr, val)
				// res += val
		}
	}
	for _, val := range arr {
		res += val
	}
	return res
}
