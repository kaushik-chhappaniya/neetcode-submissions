func carFleet(target int, position []int, speed []int) int {
	n := len(position)
	pair := make([][2]int, n)
	for i := 0; i< n; i++ {
		// creating a combined 2d array of position and speed
		pair[i] = [2]int{position[i], speed[i]}
	}
	sort.Slice(pair, func(i, j int) bool {
		// sort based on the position as its the 0th param
		//closes to target first
		return pair[i][0] > pair[j][0]
	})
	// calculate the time required to reach the target and then push onto the stack
	st := []float64{}
	for _, p := range pair {
		// time is target - position 
		// time = distance / speed
		time := float64(target- p[0]) / float64(p[1])
		st = append(st, time)
		// if new cars time is less than or equal to time before it, then it'll merge and become a fleet so remove it.
		if len(st) >= 2 && st[len(st)-1] <= st[len(st)-2] {
			st = st[:len(st)-1]
		}
	}
	// return length of stack that is fleet
	return len(st)
}
