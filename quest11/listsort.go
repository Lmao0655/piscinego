package piscine

type NodeI struct {
	Data int
	Next *NodeI
}

func getMiddle(head *NodeI) *NodeI {
	slow, fast := head, head
	for fast.Next != nil && fast.Next.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}
	return slow
}

func merge(l1, l2 *NodeI) *NodeI {
	dummy := &NodeI{}
	tail := dummy
	for l1 != nil && l2 != nil {
		if l1.Data < l2.Data {
			tail.Next = l1
			l1 = l1.Next
		} else {
			tail.Next = l2
			l2 = l2.Next
		}
		tail = tail.Next
	}
	if l1 != nil {
		tail.Next = l1
	} else {
		tail.Next = l2
	}
	return dummy.Next
}

func ListSort(l *NodeI) *NodeI {
	if l == nil || l.Next == nil {
		return l
	}
	mid := getMiddle(l)
	right := mid.Next
	mid.Next = nil
	leftSorted := ListSort(l)
	rightSorted := ListSort(right)
	return merge(leftSorted, rightSorted)
}
