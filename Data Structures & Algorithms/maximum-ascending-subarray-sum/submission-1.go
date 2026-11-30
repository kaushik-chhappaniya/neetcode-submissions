func maxAscendingSum(nums []int) int {
	sum, maxSum := nums[0], nums[0]
 for i := 1; i < len(nums); i++ {
	if nums[i] <= nums[i-1] {
		// reset only if the increasing/ decreasing sequnece changed
		sum = 0
	} 
	sum += nums[i] // add current num to sum all the times
	if sum > maxSum {
		maxSum = sum
	}
 }
 return maxSum
}