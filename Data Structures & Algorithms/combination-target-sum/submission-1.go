func combinationSum(nums []int, target int) [][]int {
    res := [][]int{}

	var dfs func(i int,set []int) 
	dfs = func(i int, set []int) {
			sum := 0 
			for _, each := range set {
				sum = sum + each
			}

		if i >= len(nums) || sum >= target{
			if sum == target {
				fmt.Println(set)
			res = append(res, set) 
			}
			return
		}
		includedSet := make([]int, len(set))
		copy(includedSet, set)
		includedSet = append(includedSet, nums[i])
		dfs(i,includedSet)
		dfs(i+1,set)

	}


	dfs(0,[]int{})
	return res 
}
