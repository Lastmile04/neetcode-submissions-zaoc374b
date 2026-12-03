
func isValidBST(root *TreeNode) bool {
	return validate(root, nil, nil)
}

func validate(node, min, max * TreeNode) bool{
	if node == nil{
		return true
	}

	if min != nil && node.Val <= min.Val{
		return false
	}

	if max != nil && node.Val >= max.Val{
		return false
	}

	return validate(node.Left, min, node) && validate(node.Right, node, max)

}