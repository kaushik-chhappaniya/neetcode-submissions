func removeKdigits(num string, k int) string {
	arr := []byte(num)
	l := 0
	for r := 0; r < len(arr); r++ {
		for l > 0 && k > 0 && arr[l-1] > arr[r] {
			l--
			k--
		}
		arr[l] = arr[r]
		l++
	}
	l -= k
	i := 0
	for i < l && arr[i] == '0' {
		i++
	}
	if i == l {
		return "0"
	}
	return string(arr[i:l])
}
