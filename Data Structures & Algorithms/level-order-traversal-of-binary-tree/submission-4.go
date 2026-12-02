

func levelOrder(root *TreeNode) [][]int {
	res := [][]int{}
	if root == nil{
		return res
	} 

	q := []*TreeNode{root}
	
	for len(q) > 0{
		levelSize := len(q)
		currentLevel:= []int{}
		for i :=0; i < levelSize; i++{
			curr := q[0]
			q =q[1:]
			currentLevel = append(currentLevel, curr.Val)

			if curr.Left != nil{
				q = append(q, curr.Left)
			}
			if curr.Right != nil{
				q = append(q, curr.Right)
			}
		}
		res = append(res, currentLevel)
	}
	return res
}
