package turing

import "fmt"

// Linkedlist: A linked list
type Linkedlist[T any] struct {
	headPos *node[T] // head as in r/w head. Not the start of the list.
}

func NewLinkedlist[T any]() *Linkedlist[T] {
	l := new(Linkedlist[T])
	return l
}

//	func (l *Linkedlist[T]) Set(index FieldIndex, value T) *Linkedlist[T] {
//		if nil == l.headPos {
//			l.headPos = newNode(index, value)
//		} else {
//			l.headPos = l.headPos.set(index, value)
//		}
//		return l
//	}

func (l *Linkedlist[T]) Set(index FieldIndex, value T) *Linkedlist[T] {
	if nil == l.headPos {
		l.headPos = newNode(index, value)
		return l
	}
	n := l.headPos
	for {
		if index == n.index {
			// current node index matches
			n.t = value
			break
		} else if index > n.index {
			// current node index is too small
			if nil == n.next {
				// there is no successor, so create one
				n = n.addSuccessor(index, value)
				break
			} else {
				if index >= n.next.index {
					// even the next node index is too small. Hence, it's safe
					// to keep iterating
					n = n.next
				} else {
					// the new index falls in-between n and n.next
					n = nodeAddMiddle(n, n.next, index, value)
					break
				}
			}
		} else {
			// current node index is too large
			if nil == n.prev {
				// there is no predecessor, so create one
				n = n.addPredecessor(index, value)
				break
			} else {
				if index <= n.prev.index {
					// even the previous node index is too small. Hence, it's safe
					// to keep iterating
					n = n.prev
				} else {
					// the new index falls in-between n.prev and n
					n = nodeAddMiddle(n.prev, n, index, value)
					break
				}
			}
		}
	}
	// Update the head position to the new node (the next added node is
	// probably nearby)
	l.headPos = n
	return l
}

func (l *Linkedlist[T]) Get(index FieldIndex) (val T, found bool) {
	found = false
	if nil == l.headPos {
		return
	}
	n := l.headPos
	for {
		if index == n.index {
			// current node index matches
			break
		} else if index > n.index {
			// current node index is too small
			if nil == n.next {
				// there is no successor
				return
			} else {
				if index >= n.next.index {
					// even the next node index is too small. Hence, it's safe
					// to keep iterating
					n = n.next
				} else {
					// the index falls in-between n and n.next
					return
				}
			}
		} else {
			// current node index is too large
			if nil == n.prev {
				// there is no predecessor
				return
			} else {
				if index <= n.prev.index {
					// even the previous node index is too small. Hence, it's safe
					// to keep iterating
					n = n.prev
				} else {
					// the new index falls in-between n.prev and n
					return
				}
			}
		}
	}
	// Update the head position to the found node (the next searched node is
	// probably nearby)
	l.headPos = n
	return n.t, true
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

func (n *node[T]) addPredecessor(index FieldIndex, value T) *node[T] {
	if index >= n.index {
		panic(fmt.Sprintf("Tried to add before node with index %d a node with larger/equal index %d", n.index, index))
	}
	prev := newNode(index, value)
	n.prev = prev
	prev.next = n
	return prev
}

func (n *node[T]) addSuccessor(index FieldIndex, value T) *node[T] {
	if index <= n.index {
		panic(fmt.Sprintf("Tried to append to node with index %d a node with smaller/equal index %d", n.index, index))
	}
	next := newNode(index, value)
	n.next = next
	next.prev = n
	return next
}

func nodeAddMiddle[T any](n1, n2 *node[T], index FieldIndex, value T) *node[T] {
	if n1.index >= n2.index {
		panic(fmt.Sprintf("Illegal value: node 1 (%d) has larger/equal index than node 2 (%d)", n1.index, n2.index))
	}
	if index <= n1.index || index >= n2.index {
		panic(fmt.Sprintf("Illegal value: new index (%d) does not fit between indices of node 1 (%d) and node 2 (%d)", index, n1.index, n2.index))
	}
	mid := newNode(index, value)
	n1.next = mid
	n2.prev = mid
	mid.prev = n1
	mid.next = n2
	return mid
}
