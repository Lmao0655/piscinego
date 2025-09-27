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

func ListReverse(l *List) {
	var prev *NodeL   // тут будет храниться "предыдущий" элемент
	current := l.Head // начинаем с головы списка
	l.Tail = l.Head   // старая голова станет хвостом
	for current != nil {
		next := current.Next // запоминаем ссылку на следующий элемент
		current.Next = prev  // разворачиваем стрелку: теперь current смотрит назад
		prev = current       // двигаем prev вперёд
		current = next       // двигаем current вперёд
	}
	l.Head = prev // новая голова = бывший хвост
}
