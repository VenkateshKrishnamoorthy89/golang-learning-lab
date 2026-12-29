// Program showing Go equivalents of Java collections: slices, maps as sets, stacks, and linked lists

package main

import (
	"container/list"
	"fmt"
)

func main() {

	//slice - list equivalent in java
	numbers := []int{1, 2, 3}
	numbers = append(numbers, 4)

	fmt.Println(numbers) // [1 2 3 4]

	//map with struct - set equivalent in java
	set := make(map[string]struct{})

	set["USA"] = struct{}{}
	set["India"] = struct{}{}

	_, exists := set["USA"]
	fmt.Println(exists) // true

	//slice - queue equivalent in java
	stack := []int{}

	stack = append(stack, 1)
	stack = append(stack, 2)

	// pop
	top := stack[len(stack)-1]
	stack = stack[:len(stack)-1]

	fmt.Println("stack first value:", stack)
	fmt.Println("top object value from stack", top)

	//Linkedlist
	l := list.New()
	l.PushBack(1)
	l.PushBack(2)

	for e := l.Front(); e != nil; e = e.Next() {
		fmt.Println("Linkedlist values", e.Value)
	}

}
