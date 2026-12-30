func subsets(nums []int) [][]int {
	res:= [][] int{}

	if len(nums) == 0 {
		return [][]int{}
	}
	var dfs func( i int, set []int) 
	dfs = func(i int, set []int) {
		// fmt.Println("set::", set)
		if i>=len(nums) {
			res = append(res, set)
			return
		} 
		
		includeSet := append([]int{}, set...)
		includeSet = append(includeSet, nums[i])
		excludeSet := set 
		// fmt.Println("includedSet::", includeSet)
		// fmt.Println("excludedSet::", excludeSet)
		
		// res = append(res,includeSet)
		// res = append(res,excludeSet)
		dfs(i+1,includeSet)
		dfs(i+1,excludeSet)

	}

	dfs(0,[]int{})
	// fmt.Println(res)
	return res 
}
