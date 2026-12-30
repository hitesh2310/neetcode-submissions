func numIslands(grid [][]byte) int {
    counter := 0
	rows, cols := len(grid),len(grid[0])
	directions := [][2]int{{0,1},{1,0},{-1,0},{0,-1}}
	isVisited := make(map[[2]int]bool)

	var bfs func(r,c int)
	bfs = func(r,c int) {
		q := [][2]int{}
		q = append(q,[2]int{r,c})

		for len(q) > 0 {
			current := q[0]
			q = q[1:]
			r,c = current[0],current[1]
			
			if !isVisited[[2]int{r,c}] {
				counter ++ 
				isVisited[[2]int{r,c}] = true
			}

			for _, dir := range directions {
				nr ,nc := r+dir[0],c+dir[1]
				if nr >=len(grid) || nr <0 || nc >= len(grid[0]) || nc < 0  || isVisited[[2]int{nr,nc}] || grid[nr][nc]!='1' {
					continue
				}
				isVisited[[2]int{nr,nc}] = true
				q = append(q,[2]int{nr,nc})

			}
		}
	}

	for i:=0;i<rows;i++ {
		for j:=0;j<cols;j++ {
			if grid[i][j] == '1' {
				bfs(i,j)
			}
		}
	}

	return counter 
}
