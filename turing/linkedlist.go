package turing

// Linkedlist: A linked list
type Linkedlist[T any] struct {
	headPos *node[T] // head as in r/w head. Not the start of the list.
}

func NewLinkedlist[T any]() *Linkedlist[T] {
	l := new(Linkedlist[T])
	return l
}

func (l *Linkedlist[T]) Set(index FieldIndex, value T) *Linkedlist[T] {
	if nil == l.headPos {
		l.headPos = newNode(index, value)
	} else {
		l.headPos = l.headPos.set(index, value)
	}
	return l
}

func (l *Linkedlist[T]) Get(index FieldIndex) (val T, found bool) {
	if nil == l.headPos {
		found = false
		return
	}
	return l.headPos.get(index)
}

// node: Internal, used by LinkedList
type node[T any] struct {
	index FieldIndex
	t     T
	prev  *node[T]
	next  *node[T]
}

func newNode[T any](index FieldIndex, value T) *node[T] {
	n := new(node[T])
	n.index = index
	n.t = value
	return n
}

func (n *node[T]) get(index FieldIndex) (val T, found bool) {
	if index == n.index {
		return n.t, true
	} else if index > n.index {
		if nil == n.next {
			found = false
			return
		}
		return n.next.get(index)
	} else {
		if nil == n.prev {
			found = false
			return
		}
		return n.prev.get(index)
	}
}

func (n *node[T]) set(index FieldIndex, value T) *node[T] {
	if index == n.index {
		n.t = value
		return n
	} else if index > n.index {
		if nil == n.next {
			n.next = newNode(index, value)
			n.next.prev = n
			return n.next
		}
		return n.next.set(index, value)
	} else {
		if nil == n.prev {
			n.prev = newNode(index, value)
			n.prev.next = n
			return n.prev
		}
		return n.prev.set(index, value)
	}
}
