func generate(numRows int) [][]int {
	res := [][]int{{1}}
	for i:=0; i< numRows-1; i++ {
		temp := make([]int, len(res[len(res)-1])+2)
		copy(temp[1:], res[len(res)-1])
		row := make([]int, len(res[len(res)-1])+1)
		for j := 0; j < len(row); j++ {
			row[j] = temp[j] + temp[j+1]
		}
		res = append(res, row)
	}
	return res
}
