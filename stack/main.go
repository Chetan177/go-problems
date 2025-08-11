package main

import "fmt"

type stack struct {
	arr []int
}

func (s *stack) push(node int) {
	s.arr = append(s.arr, node)
}

func (s *stack) pop() int {
	n := len(s.arr)
	val := s.arr[n-1]
	s.arr = s.arr[:n-1]
	return val
}

func (s *stack) IsEmpty() bool {
	return len(s.arr) == 0
}

func main() {
	s := stack{}
	s.push(1)
	s.push(2)
	s.push(3)
	fmt.Println(s.arr)
	fmt.Println(s.pop())
	fmt.Println(s.pop())
}
