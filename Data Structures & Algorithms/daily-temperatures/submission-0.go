func dailyTemperatures(temperatures []int) []int {
	res := make([]int,len(temperatures))
	stk := make([]int,0)

	for index, temperature := range temperatures {
		 for len(stk) > 0 && temperature > temperatures[stk[len(stk)-1]] {
			diff := index - stk[len(stk)-1] 
			res[stk[len(stk)-1]] = diff
			if len(stk) > 0 {
			stk = stk[:len(stk)-1]
			 }
		  } 
		stk = append(stk,index)

	}
	return res
}
