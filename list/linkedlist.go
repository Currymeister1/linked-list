package list

import (
	"cmp"
	"fmt"
)

type node[E cmp.Ordered] struct {
	value E
	next  *node[E]
}

type LinkedList[E cmp.Ordered] struct {
	node *node[E]
	len  int
}

func (ll *LinkedList[E]) Add(val E) {
	if ll.len == 0 {
		ll.node = &node[E]{value: val}
		ll.len++
		return
	}

	ok := ll.node.Add(val)
	if ok {
		ll.len++
	}
}

func (ll LinkedList[E]) Print() {
	if ll.len == 0 {
		fmt.Println("List is empty! length = 0")
		return
	}

	fmt.Printf("The length of the linked list is %d\n", ll.len)
	fmt.Println("Contents are: ")
	ll.node.Print()
}

func (ll *LinkedList[E]) Insert(val E, pos int) {
	if pos > ll.len {
		fmt.Println("Out of bound error")
		return
	}

	if pos == 0 {
		node := &node[E]{value: val, next: ll.node}
		ll.node = node
		ll.len++
		return
	}

	ok := ll.node.Insert(val, 0, pos)
	if ok {
		ll.len++
	}
}

func (ll LinkedList[E]) Index(val E) int {
	return ll.node.Index(val)
}

func (n *node[E]) Add(val E) bool {
	if n.next == nil {
		n.next = &node[E]{value: val}
		return true
	}
	return n.next.Add(val)
}

func (n *node[E]) Insert(val E, start, pos int) bool {
	if start == pos-1 {
		newnode := &node[E]{value: val, next: n.next}
		n.next = newnode
		return true
	}
	return n.next.Insert(val, start+1, pos)
}

func (node *node[E]) Index(val E) int {
	if node == nil {
		return -1
	}
	if node.value == val {
		return 0
	}

	return 1 + node.next.Index(val)
}

func (node *node[E]) Print() {
	if node == nil {
		return
	}
	fmt.Println(node.value)
	node.next.Print()

}
