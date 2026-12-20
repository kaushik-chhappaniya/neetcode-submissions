func removeDuplicates(s string, k int) string {
	st := []int{}
	arr := []byte(s)
	n := len(arr)
	i := 0

	for i < n {
		if i == 0 || arr[i] != arr[i-1] {
			st = append(st, 1)
		}  else {
			st[len(st)-1]++
			if st[len(st)-1] == k {
				st = st[:len(st)-1]
				arr = append(arr[:i-k+1], arr[i+1:]...)
				i -= k
				n -= k
			}
		}
		i++
	}
	return string(arr)
}
