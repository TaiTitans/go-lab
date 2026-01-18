package main

import (
	"container/heap"
	"fmt"
)

// IntHeap is a base heap implementation (defaults to Min-Heap)
type IntHeap []int

func (h IntHeap) Len() int           { return len(h) }
func (h IntHeap) Less(i, j int) bool { return h[i] < h[j] } // Min-Heap: smaller values are higher priority
func (h IntHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *IntHeap) Push(x any) {
	*h = append(*h, x.(int))
}

func (h *IntHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

// MaxHeap embeds IntHeap and overrides Less for Max-Heap behavior
type MaxHeap struct{ IntHeap }

// Less for MaxHeap: larger values are higher priority
func (h MaxHeap) Less(i, j int) bool { return h.IntHeap[i] > h.IntHeap[j] }

func main() {
	fmt.Println("=== Max Heap ===")
	maxH := &MaxHeap{}
	heap.Init(maxH)
	
	// Push items
	heap.Push(maxH, 10)
	heap.Push(maxH, 20)
	heap.Push(maxH, 5)

	fmt.Printf("Heap: %v\n", maxH.IntHeap)
	fmt.Printf("Head (Max): %d\n", maxH.IntHeap[0]) // 20

	// Pop items
	popped := heap.Pop(maxH).(int)
	fmt.Printf("Popped: %d\n", popped) // 20
	fmt.Printf("Head after pop: %d\n", maxH.IntHeap[0]) // 10

	fmt.Println("\n=== Min Heap ===")
	minH := &IntHeap{}
	heap.Init(minH)

	heap.Push(minH, 10)
	heap.Push(minH, 20)
	heap.Push(minH, 5)

	fmt.Printf("Heap: %v\n", *minH)
	fmt.Printf("Head (Min): %d\n", (*minH)[0]) // 5
}
