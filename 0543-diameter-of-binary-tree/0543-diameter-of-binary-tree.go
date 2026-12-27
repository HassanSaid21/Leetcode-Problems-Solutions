func diameterOfBinaryTree(root *TreeNode) int {
    diameter := 0

    var treeTraverse func(node *TreeNode) int
    treeTraverse = func(node *TreeNode) int {
        if node == nil {
            return 0
        }

        left := treeTraverse(node.Left)
        right := treeTraverse(node.Right)

            diameter = max(left + right , diameter)
     

       return  1+ max(right, left)
    }

    treeTraverse(root)
    return diameter
}