func findRedundantConnection(edges [][]int) []int {
    res := []int{}
	nodeMap := make(map[int][]int)
	isVisited := make(map[int]bool)

	var dfs func(node, parent int) bool 
	dfs = func(node,parent int) bool {
	
	if isVisited[node] {
		return false
	}
	
	isVisited[node] = true
	
	for _,neighbor := range nodeMap[node] {
		if neighbor == parent {
			continue
		}
			if !dfs(neighbor,node) {
				return false
			}
	}
	 return true
	}


	for _,edge := range edges {
		u,v := edge[0],edge[1]
		nodeMap[u] = append(nodeMap[u],v)
		nodeMap[v] = append(nodeMap[v],u)
		if !dfs(edge[0],-1) {
			return edge
		}
		
		for i:=1; i <=len(edges);i++ {
			isVisited[i] = false
		}
	}
	return res  
}