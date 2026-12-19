/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func minDepth(root *TreeNode) int {
    if root == nil { return 0 }
    ans := math.MaxInt
    var solve func(cur *TreeNode, d int)
    solve = func(cur *TreeNode, d int) {
        if cur == nil { return }
        if cur.Left == nil && cur.Right == nil {
            ans = min(ans, d)
        }
        solve(cur.Left, d+1)
        solve(cur.Right, d+1)
    }
    solve(root, 1)
    return ans
}