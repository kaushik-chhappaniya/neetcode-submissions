func sumCounts(nums []int) int {
n := len(nums)
res :=0
for i:= 0; i< n;i++ {
	seen := map[int]bool{}
	for j:=i; j< n;j++{
		seen[nums[j]] = true
		res += len(seen) * len(seen)
	}
}	
return res
}
