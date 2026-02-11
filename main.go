package main

import "fmt"

type Stack struct {
	stack []int
}

func main() {
	stackA, stackB := Stack{}, Stack{}
	stackA.Push(5)
	stackA.Push(8)
	stackA.Push(6)
	stackA.Push(3)
	stackA.Push(1)
	stackA.Push(2)

	fmt.Println(stackA)
	rra(&stackA)

	fmt.Println("A: ", stackA)
	fmt.Println("B: ", stackB)
}

func (s *Stack) Push(num int) {
	s.stack = append(s.stack, num)
}

func (s *Stack) Pop() (int, string) {
	if len(s.stack) == 0 {
		return 0, "Stack is empty"
	}

	num := s.stack[len(s.stack)-1]
	s.stack = s.stack[:len(s.stack)-1]

	return num, "nil"
}

func pa(A, B *Stack) {
	// Get top item in B
	item, _ := B.Pop()

	// Put item to A
	A.Push(item)
}

func pb(A, B *Stack) {
	// Get top item in A
	item, _ := A.Pop()

	// Put item to B
	B.Push(item)
}

func sa(A *Stack) {
	// Swap first 2 elements of A
	A.stack[0], A.stack[1] = A.stack[1], A.stack[0]
}

func sb(B *Stack) {
	// Swap first 2 elements of B
	B.stack[0], B.stack[1] = B.stack[1], B.stack[0]
}

func ss(A, B *Stack) {
	// Swap first 2 elements of A & B : Do sa && sb
	sa(A)
	sb(B)
}

func ra(A *Stack) {
	// Rotate A: First element becomes last, 2nd becomes 1st-> shift up
	first_item := A.stack[0]

	// Shft up
	A.stack = append(A.stack[1:], first_item)
}

func rb(B *Stack) {
	// Rotate A: First element becomes last, 2nd becomes 1st-> shift up
	first_item := B.stack[0]

	// Shft up
	B.stack = append(B.stack[1:], first_item)
}

func rr(A, B *Stack) {
	// Do ra & rb
	ra(A)
	rb(B)
}

func rra(A *Stack) {
	// Reverse-rotate A ->reverse ra -> shift down
	last_item := A.stack[len(A.stack)-1]
	newStack := append([]int{last_item}, A.stack[:len(A.stack)-1]...)
	A.stack = newStack
}

func rrb(B *Stack) {
	// Reverse-rotate A ->reverse ra -> shift down
	last_item := B.stack[len(B.stack)-1]
	newStack := append([]int{last_item}, B.stack[:len(B.stack)-1]...)
	B.stack = newStack
}

func rrr(A, B *Stack) {
	// Reverse-Rotate A & Reverse Rotate B
	rra(A)
	rrb(B)
}
