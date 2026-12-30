func validTree(n int, edges [][]int) bool {
	visited := make(map[int]bool)
	nodeMap := make(map[int][]int)
	

	for _, edge := range edges {
		nodeMap[edge[0]] = append(nodeMap[edge[0]], edge[1])
		nodeMap[edge[1]] = append(nodeMap[edge[1]], edge[0])
	}

	var dfs func(node, parent int) bool 
	dfs = func(node,parent int)bool{
		if visited[node] {
			return false
		}	
		visited[node] = true
		for _, neighbor := range nodeMap[node] {

			if parent == neighbor {
				continue
			}
			if  !dfs(neighbor,node){
				return false
			}

		}
		return true
	}


	if !dfs(0,-1) {
		return false
	}

	if  len(visited) != n {
		return false
	}
	
	return true
}
