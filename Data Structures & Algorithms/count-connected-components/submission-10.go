func countComponents(n int, edges [][]int) int {
    count := 0 
	visited := make(map[int]bool)
	nodeMap := make(map[int][]int)

	for _, edge := range edges {
		node, neighbor := edge[0], edge[1]
		nodeMap[node] = append(nodeMap[node],neighbor)
		nodeMap[neighbor] = append(nodeMap[neighbor], node)
	}

	var dfs func(node int) 
	dfs = func(node int) {
		if visited[node] {
			return 
		}
		visited[node] = true
		for _, neighbor := range nodeMap[node] {
			dfs(neighbor)
		}
	}
	
	
	
	for i:=0;i<n;i++ {
		if !visited[i] {
			count++
			dfs(i)
		}
	}

	return count
}
