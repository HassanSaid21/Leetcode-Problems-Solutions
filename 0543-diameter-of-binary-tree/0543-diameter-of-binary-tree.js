var diameterOfBinaryTree = function(root) {
    let diameter = 0;

    function treeTraverse(node) {
        if (node === null) {
            return 0;
        }

        const leftDepth = treeTraverse(node.left);
        const rightDepth = treeTraverse(node.right);

        diameter = Math.max(diameter, leftDepth + rightDepth);

        return 1 + Math.max(leftDepth, rightDepth);
    }

    treeTraverse(root);

    return diameter;
};