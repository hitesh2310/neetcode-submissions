/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func diameterOfBinaryTree(root *TreeNode) int {
	diameter := 0
	var dfs func(node *TreeNode) int
	dfs = func(node *TreeNode) int {
		if node == nil {
			return 0
		}
		
		leftDepth := dfs(node.Left) 
		rightDepth := dfs(node.Right) 
		diameter = maxOf(leftDepth+rightDepth, diameter)

		return maxOf(leftDepth,rightDepth)+1
	}


	depth := dfs(root)
	fmt.Println(depth, diameter)
	return diameter
}


func maxOf(a, b int) int {
	if a > b {
	return a
	}
	return b
}
