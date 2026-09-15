/**
 * Copyright (C) 2026 Abzicht (https://github.com/abzicht)
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program.  If not, see <https://www.gnu.org/licenses/>.
 */
package turing

import (
	"fmt"
	"iter"
)

/*
* Linkedlist: A linked list.
* Optimized for consecutive operations in the same "area".
*
* Description
* ===========
* Consider the set of entries E.
* The list remembers the entry e_i, with (i in {0..|E|-1}). e_i is the entry
* that was accessed by the latest get/set operation.

* Setting / Getting an entry e_j is performed in O(|i-j|).

* This list is intended for use as "tape" in Turing Machines.
* As those only move one entry/cell at a time (|i-j|=1), its time consumption
* in Turing Machines is O(1).
 */
type Linkedlist[T any] struct {
	start   *node[T] // The leftmost element
	end     *node[T] // The rightmost element
	current *node[T] // The latest element that was accessed
}

func NewLinkedlist[T any]() *Linkedlist[T] {
	l := new(Linkedlist[T])
	return l
}

// Iterate over all elements in the linked list
func (l *Linkedlist[T]) Enumerate() iter.Seq2[int64, T] {
	return func(yield func(int64, T) bool) {
		n := l.start
		for nil != n {
			if !yield(n.index, n.t) {
				return
			}
			n = n.next
		}
	}
}

// Add a new entry at the given index. Index can be any number in int64.
func (l *Linkedlist[T]) Set(index int64, value T) *Linkedlist[T] {
	if nil == l.current {
		l.current = newNode(index, value)
		l.start = l.current
		l.end = l.current
		return l
	}
	n := l.current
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
				l.end = n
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
				l.start = n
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
	l.current = n
	return l
}

// Return the node at the given index. found is false, iff there is no
// matching entry.
func (l *Linkedlist[T]) getNode(index int64) (n *node[T], found bool) {
	found = false
	if nil == l.current {
		return
	}
	n = l.current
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
	l.current = n
	return n, true
}

// Return the value at the given index. found is false, iff there is no
// matching entry.
func (l *Linkedlist[T]) Get(index int64) (val T, found bool) {
	var n *node[T]
	n, found = l.getNode(index)
	if found {
		val = n.t
	}
	return
}

func (l *Linkedlist[T]) Unset(index int64) *Linkedlist[T] {
	n, found := l.getNode(index)
	if !found {
		return l
	}
	if nil == n.prev && nil == n.next {
		l.current = nil
		return l
	}
	if nil != n.prev && nil != n.next {
		l.current = n.prev
		n.prev.next = n.next
		n.next.prev = n.prev
	}
	if nil == n.prev {
		l.current = n.next
		l.start = n.next
		n.next.prev = nil
	}
	if nil == n.next {
		l.current = n.prev
		l.end = n.prev
		n.prev.next = nil
	}
	return l
}

// node: Internal, used by LinkedList
type node[T any] struct {
	index int64
	t     T
	prev  *node[T]
	next  *node[T]
}

func newNode[T any](index int64, value T) *node[T] {
	n := new(node[T])
	n.index = index
	n.t = value
	return n
}

// Add a predecessor to the given node
func (n *node[T]) addPredecessor(index int64, value T) *node[T] {
	if index >= n.index {
		panic(fmt.Sprintf("Tried to add before node with index %d a node with larger/equal index %d", n.index, index))
	}
	prev := newNode(index, value)
	n.prev = prev
	prev.next = n
	return prev
}

// Add a successor to the given node
func (n *node[T]) addSuccessor(index int64, value T) *node[T] {
	if index <= n.index {
		panic(fmt.Sprintf("Tried to append to node with index %d a node with smaller/equal index %d", n.index, index))
	}
	next := newNode(index, value)
	n.next = next
	next.prev = n
	return next
}

// Add a node in-between two existing nodes
func nodeAddMiddle[T any](n1, n2 *node[T], index int64, value T) *node[T] {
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
