func maxAreaOfIsland(grid [][]int) int {
    res := 0
	rows,cols := len(grid),len(grid[0])
	directions := [][]int{{-1,0},{0,-1},{1,0},{0,1}}
	isVisited := make(map[[2]int]bool)

	var bfs func(r,c int) int
	bfs = func(r,c int) int {
		counter := 1
		q := [][]int{[]int{r,c}}

		isVisited[[2]int{r,c}] = true
		for len(q) > 0 {
			r,c = q[0][0],q[0][1]
			q = q[1:]

			for _, dir := range directions {
				nr,nc:= r+dir[0], c + dir[1]

				if nr <0 || nr >=rows || nc <0 || nc >=cols || grid[nr][nc]!=1 || isVisited[[2]int{nr,nc}] {
					continue
				}

				counter = counter + 1
				isVisited[[2]int{nr,nc}] = true
				q = append(q,[]int{nr,nc})
			}	

		}
		return counter
	}


	for i:=0;i<rows;i++ {
		for j:=0;j<cols;j++ {

			if grid[i][j] == 1 {
				counter:= bfs(i,j)
				res = maxOf(res,counter)
			}
		}
	}
	return res 
}


func maxOf(a, b int) int {
	if a > b {
		return a 
	}
	return b 
}