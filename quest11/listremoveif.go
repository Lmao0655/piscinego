package piscine

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

func ListPushBack(l *List, data interface{}) {
	newNode := &NodeL{Data: data}
	if l.Head == nil {
		l.Head = newNode
		l.Tail = newNode
	} else {
		l.Tail.Next = newNode
		l.Tail = newNode
	}
}

func ListRemoveIf(l *List, data_ref interface{}) {
	for l.Head != nil && l.Head.Data == data_ref {
		l.Head = l.Head.Next
	}
	it := l.Head
	for it != nil && it.Next != nil {
		if it.Next.Data == data_ref {
			it.Next = it.Next.Next
		} else {
			it = it.Next
		}
	}
	l.Tail = nil
	for node := l.Head; node != nil; node = node.Next {
		l.Tail = node
	}
}
