func makeGood(s string) string {
	arr := []byte(s) // convert string to byte array
	l := 0
	for r := 0; r < len(arr); r++ {
		// if l>0 adn char at r forms a bad pair then decreament and pop pair
		if l > 0 && abs(int(arr[r]) - int(arr[l-1])) == 32 {
			l--
		} else {
			arr[l] = arr[r]
			l++
		}
	}
	return string(arr[:l])
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
