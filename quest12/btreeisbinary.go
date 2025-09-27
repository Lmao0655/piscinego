package piscine

type TreeNode struct {
	Left, Right, Parent *TreeNode
	Data                string
}

func BTreeInsertData(root *TreeNode, data string) *TreeNode {
	if root == nil {
		return &TreeNode{Data: data, Parent: nil}
	}
	if data < root.Data {
		if root.Left == nil {
			root.Left = &TreeNode{Data: data, Parent: root}
		} else {
			BTreeInsertData(root.Left, data)
		}
	} else if data > root.Data {
		if root.Right == nil {
			root.Right = &TreeNode{Data: data, Parent: root}
		} else {
			BTreeInsertData(root.Right, data)
		}
	}
	return root
}

func checkBST(node *TreeNode, min, max string) bool {
	if node == nil {
		return true
	}
	if (min != "" && node.Data <= min) || (max != "" && node.Data >= max) {
		return false
	}
	return checkBST(node.Left, min, node.Data) && checkBST(node.Right, node.Data, max)
}

func BTreeIsBinary(root *TreeNode) bool {
	return checkBST(root, "", "")
}
