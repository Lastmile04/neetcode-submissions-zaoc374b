func lowestCommonAncestor(root *TreeNode, p *TreeNode, q *TreeNode) *TreeNode {
    
	if root == nil || p == nil || q == nil {
		return nil
	}
	return dfs(root, p, q)
	
}

func dfs(r *TreeNode, p *TreeNode, q *TreeNode) *TreeNode{
	if r == nil {
		return nil
	}
	if r.Val == p.Val || r.Val == q.Val {
		return r
	}
	if r.Val > p.Val && r.Val > q.Val {
		return dfs(r.Left, p, q)
	}
	if r.Val < p.Val && r.Val < q.Val {
		return dfs(r.Right, p, q)
	}
	return r
}
