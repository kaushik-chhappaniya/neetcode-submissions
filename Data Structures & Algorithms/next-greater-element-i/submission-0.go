func nextGreaterElement(nums1 []int, nums2 []int) []int {
	hm1 := make(map[int]int)
	for i, v := range nums1 {
		hm1[v] = i
	}

	res := make([]int, len(nums1))
	for i := range res {
		res[i] = -1
	}

	for i:=0; i< len(nums2); i++ {
		if _, ok := hm1[nums2[i]]; !ok {
			continue
		}
		for j := i+1; j < len(nums2); j++ {
			if nums2[j] > nums2[i] {
				id := hm1[nums2[i]]
				res[id] = nums2[j]
				break
			}
		}
	}
	return res
}
