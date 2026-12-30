func canFinish(numCourses int, prerequisites [][]int) bool {
    
	nodeMap := make(map[int][]int)
	isVisited := make(map[int]bool)
	isCycle := make(map[int]bool)

	for _,prerequisite := range prerequisites {
		course,prerequisiteCourse :=   		prerequisite[1],prerequisite[0]
		nodeMap[course] = append(nodeMap[course], prerequisiteCourse)
	}


	var dfs func(course int) bool 
	dfs = func(course int) bool {
		
		
		if isVisited[course] {
			return true
		}

		if isCycle[course] {
			return false
		}
		
		isCycle[course] = true
		for _, neighbor := range nodeMap[course] {

			if !dfs(neighbor) {
				return false
			}
		}
		isVisited[course] = true
		return true
	}

	
	for course := range numCourses {
		if !dfs(course) {
			return false
		}

	}


	if len(isVisited)!= numCourses {
		return false
	}
	return true
}
