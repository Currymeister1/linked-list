package main

import (
	"fmt"

	"github.com/Currymeister1/linked-list/list"
)

func main() {
	ll := list.LinkedList[int]{}

	ll.Add(5)
	ll.Add(6)
	ll.Add(15)
	ll.Add(80)

	ll.Insert(9, 0)
	// 9, 5, 6, 15, 80

	//Expected: 9, 5, 6, 43, 15, 80
	ll.Insert(43, 3)

	//Expected: 9, 5, 6, 43, 15, 80, 11
	ll.Insert(11, 6)

	ll.Print()

	i := 9
	fmt.Printf("The index of %d is %d\n", i, ll.Index(i))
}
