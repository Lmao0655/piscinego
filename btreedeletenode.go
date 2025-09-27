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

func BTreeSearchItem(root *TreeNode, elem string) *TreeNode {
	if root == nil {
		return nil
	}
	if elem == root.Data {
		return root
	}
	if elem < root.Data {
		return BTreeSearchItem(root.Left, elem)
	}
	return BTreeSearchItem(root.Right, elem)
}

func BTreeTransplant(root, node, rplc *TreeNode) *TreeNode {
	if node.Parent == nil {
		root = rplc
	} else if node == node.Parent.Left {
		node.Parent.Left = rplc
	} else {
		node.Parent.Right = rplc
	}
	if rplc != nil {
		rplc.Parent = node.Parent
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

func BTreeDeleteNode(root, node *TreeNode) *TreeNode {
	if node.Left == nil {
		// нет левого поддерева → заменяем правым
		return BTreeTransplant(root, node, node.Right)
	} else if node.Right == nil {
		// нет правого поддерева → заменяем левым
		return BTreeTransplant(root, node, node.Left)
	}
	// если есть оба ребёнка → ищем минимум в правом поддереве
	successor := node.Right
	for successor.Left != nil {
		successor = successor.Left
	}
	if successor.Parent != node {
		// переносим successor на место его правого ребёнка
		root = BTreeTransplant(root, successor, successor.Right)
		// successor получает правое поддерево node
		successor.Right = node.Right
		successor.Right.Parent = successor
	}
	// заменяем node на successor
	root = BTreeTransplant(root, node, successor)
	successor.Left = node.Left
	successor.Left.Parent = successor
	return root
}
