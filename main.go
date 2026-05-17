package main

import (
	"errors"
	"fmt"
	"sync"
)

// STACKS //

type Stack interface {
	Push(value interface{})
	Pop() (interface{}, error)
	Peek() (interface{}, error)
	IsEmpty() bool
	Size() int
}

// Stack usando slice //

type ArrayStack struct {
	items []interface{}
}

func (s *ArrayStack) Push(value interface{}) {
	s.items = append(s.items, value)
}

func (s *ArrayStack) Pop() (interface{}, error) {
	if s.IsEmpty() {
		return nil, errors.New("la pila esta vacia")
	}

	last := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]

	return last, nil
}

func (s *ArrayStack) Peek() (interface{}, error) {
	if s.IsEmpty() {
		return nil, errors.New("la pila esta vacia")
	}

	return s.items[len(s.items)-1], nil
}

func (s *ArrayStack) IsEmpty() bool {
	return len(s.items) == 0
}

func (s *ArrayStack) Size() int {
	return len(s.items)
}

// Stack usando lista enlazada

type StackNode struct {
	value interface{}
	next  *StackNode
}

type ListStack struct {
	top  *StackNode
	size int
}

func (s *ListStack) Push(value interface{}) {
	newNode := &StackNode{
		value: value,
		next:  s.top,
	}

	s.top = newNode
	s.size++
}

func (s *ListStack) Pop() (interface{}, error) {
	if s.IsEmpty() {
		return nil, errors.New("la pila esta vacia")
	}

	value := s.top.value
	s.top = s.top.next
	s.size--

	return value, nil
}

func (s *ListStack) Peek() (interface{}, error) {
	if s.IsEmpty() {
		return nil, errors.New("la pila esta vacia")
	}

	return s.top.value, nil
}

func (s *ListStack) IsEmpty() bool {
	return s.size == 0
}

func (s *ListStack) Size() int {
	return s.size
}

// QUEUES //

type Queue interface {
	Enqueue(value interface{})
	Dequeue() (interface{}, error)
	Front() (interface{}, error)
	IsEmpty() bool
	Size() int
}

// Cola circular //

type CircularQueue struct {
	items []interface{}
	size  int
}

func (q *CircularQueue) Enqueue(value interface{}) {
	q.items = append(q.items, value)
	q.size++
}

func (q *CircularQueue) Dequeue() (interface{}, error) {
	if q.IsEmpty() {
		return nil, errors.New("la cola esta vacia")
	}

	first := q.items[0]
	q.items = q.items[1:]
	q.size--

	return first, nil
}

func (q *CircularQueue) Front() (interface{}, error) {
	if q.IsEmpty() {
		return nil, errors.New("la cola esta vacia")
	}

	return q.items[0], nil
}

func (q *CircularQueue) IsEmpty() bool {
	return q.size == 0
}

func (q *CircularQueue) Size() int {
	return q.size
}

// Cola de prioridad

type PriorityItem struct {
	value    interface{}
	priority int
}

type PriorityQueue struct {
	items []PriorityItem
}

func (q *PriorityQueue) Enqueue(value interface{}, priority int) {
	item := PriorityItem{
		value:    value,
		priority: priority,
	}

	q.items = append(q.items, item)

	for i := len(q.items) - 1; i > 0; i-- {
		if q.items[i].priority > q.items[i-1].priority {
			q.items[i], q.items[i-1] = q.items[i-1], q.items[i]
		}
	}
}

func (q *PriorityQueue) Dequeue() (interface{}, error) {
	if len(q.items) == 0 {
		return nil, errors.New("la cola esta vacia")
	}

	first := q.items[0]
	q.items = q.items[1:]

	return first.value, nil
}

// Cola concurrente //

type ConcurrentQueue struct {
	items []interface{}
	mutex sync.Mutex
}

func (q *ConcurrentQueue) Enqueue(value interface{}) {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	q.items = append(q.items, value)
}

func (q *ConcurrentQueue) Dequeue() (interface{}, error) {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	if len(q.items) == 0 {
		return nil, errors.New("cola vacia")
	}

	first := q.items[0]
	q.items = q.items[1:]

	return first, nil
}

// LINKED LISTS //

type LinkedList interface {
	InsertAt(index int, value interface{}) error
	RemoveAt(index int) (interface{}, error)
	GetAt(index int) (interface{}, error)
	Size() int
}

// Nodo //

type Node struct {
	value interface{}
	next  *Node
	prev  *Node
}

// Lista simple //

type SinglyLinkedList struct {
	head *Node
	size int
}

func (l *SinglyLinkedList) InsertAt(index int, value interface{}) error {
	if index < 0 || index > l.size {
		return errors.New("indice invalido")
	}

	newNode := &Node{value: value}

	if index == 0 {
		newNode.next = l.head
		l.head = newNode
		l.size++
		return nil
	}

	current := l.head

	for i := 0; i < index-1; i++ {
		current = current.next
	}

	newNode.next = current.next
	current.next = newNode
	l.size++

	return nil
}

func (l *SinglyLinkedList) RemoveAt(index int) (interface{}, error) {
	if index < 0 || index >= l.size {
		return nil, errors.New("indice invalido")
	}

	if index == 0 {
		value := l.head.value
		l.head = l.head.next
		l.size--
		return value, nil
	}

	current := l.head

	for i := 0; i < index-1; i++ {
		current = current.next
	}

	value := current.next.value
	current.next = current.next.next
	l.size--

	return value, nil
}

func (l *SinglyLinkedList) GetAt(index int) (interface{}, error) {
	if index < 0 || index >= l.size {
		return nil, errors.New("indice invalido")
	}

	current := l.head

	for i := 0; i < index; i++ {
		current = current.next
	}

	return current.value, nil
}

func (l *SinglyLinkedList) Size() int {
	return l.size
}

// Lista doble //

type DoublyLinkedList struct {
	head *Node
	tail *Node
	size int
}

// Lista circular //

type CircularLinkedList struct {
	head *Node
	tail *Node
	size int
}

// MAIN //

func main() {

	fmt.Println("===== STACK =====")

	stack := ArrayStack{}

	stack.Push("Go")
	stack.Push("Java")
	stack.Push("Python")

	value, _ := stack.Pop()
	fmt.Println("Elemento eliminado:", value)

	fmt.Println("Tamano stack:", stack.Size())

	fmt.Println("\n===== QUEUE =====")

	queue := CircularQueue{}

	queue.Enqueue("Ana")
	queue.Enqueue("Luis")
	queue.Enqueue("Pedro")

	front, _ := queue.Dequeue()
	fmt.Println("Sale de la cola:", front)

	fmt.Println("Tamano cola:", queue.Size())

	fmt.Println("\n===== PRIORITY QUEUE =====")

	priorityQueue := PriorityQueue{}

	priorityQueue.Enqueue("Cliente normal", 1)
	priorityQueue.Enqueue("Cliente VIP", 5)
	priorityQueue.Enqueue("Cliente premium", 3)

	priority, _ := priorityQueue.Dequeue()
	fmt.Println("Atendiendo:", priority)

	fmt.Println("\n===== LINKED LIST =====")

	list := SinglyLinkedList{}

	list.InsertAt(0, "Tarea 1")
	list.InsertAt(1, "Tarea 2")
	list.InsertAt(2, "Tarea 3")

	item, _ := list.GetAt(1)
	fmt.Println("Elemento en posicion 1:", item)

	removed, _ := list.RemoveAt(1)
	fmt.Println("Elemento eliminado:", removed)

	fmt.Println("Tamano lista:", list.Size())

	fmt.Println("\n===== CONCURRENT QUEUE =====")

	concurrentQueue := ConcurrentQueue{}

	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {

		wg.Add(1)

		go func(num int) {
			defer wg.Done()

			concurrentQueue.Enqueue(fmt.Sprintf("Proceso %d", num))
		}(i)
	}

	wg.Wait()

	fmt.Println("Procesos agregados a la cola concurrente:", len(concurrentQueue.items))
}
