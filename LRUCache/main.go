package main

import (
	"fmt"
	"sync"
)

////////////////////////////////////////////////////////////////
//////////////////////// DESIGN OVERVIEW ///////////////////////
////////////////////////////////////////////////////////////////

/*
LRU CACHE (Least Recently Used)

GOAL:
Implement cache with:
- O(1) Get
- O(1) Put
- Evict least recently used item when capacity exceeded
- Thread-safe

--------------------------------------------------------------

CORE IDEA:

We combine:

1. HashMap → O(1) lookup
2. Doubly Linked List → O(1) insert, delete, move-to-front

WHY DO WE NEED DLL?

Because when a key is accessed:
- It becomes "most recently used"
- We must move it to the front

When capacity exceeds:
- Remove from tail (least recently used)

--------------------------------------------------------------

STRUCTURE:

LRUCache
 ├── capacity
 ├── map[key]*Node
 ├── head (dummy)
 ├── tail (dummy)
 ├── mutex

Node
 ├── key
 ├── value
 ├── prev
 ├── next

--------------------------------------------------------------
*/

////////////////////////////////////////////////////////////////
//////////////////////// NODE /////////////////////////////////
////////////////////////////////////////////////////////////////

/*
Node represents a single entry in cache.

We store key also inside node because:
When evicting from tail, we need to remove it from hashmap.
*/
type Node struct {
	key   int
	value int
	prev  *Node
	next  *Node
}

////////////////////////////////////////////////////////////////
//////////////////////// LRU CACHE /////////////////////////////
////////////////////////////////////////////////////////////////

type LRUCache struct {
	capacity int
	cache    map[int]*Node
	head     *Node
	tail     *Node
	mu       sync.Mutex
}

////////////////////////////////////////////////////////////////
//////////////////////// CONSTRUCTOR ///////////////////////////
////////////////////////////////////////////////////////////////

/*
NewLRUCache initializes:

- capacity
- hashmap
- dummy head and tail
- Connect head <-> tail
*/
func NewLRUCache(capacity int) *LRUCache {

	head := &Node{}
	tail := &Node{}

	head.next = tail
	tail.prev = head

	return &LRUCache{
		capacity: capacity,
		cache:    make(map[int]*Node),
		head:     head,
		tail:     tail,
	}
}

////////////////////////////////////////////////////////////////
//////////////////////// INTERNAL HELPERS //////////////////////
////////////////////////////////////////////////////////////////

/*
addToFront adds node right after head.

Most recently used items are near head.
*/
func (l *LRUCache) addToFront(node *Node) {
	node.prev = l.head
	node.next = l.head.next

	l.head.next.prev = node
	l.head.next = node
}

/*
removeNode removes node from DLL.
*/
func (l *LRUCache) removeNode(node *Node) {
	node.prev.next = node.next
	node.next.prev = node.prev
}

/*
moveToFront:
Used when key is accessed.
*/
func (l *LRUCache) moveToFront(node *Node) {
	l.removeNode(node)
	l.addToFront(node)
}

////////////////////////////////////////////////////////////////
//////////////////////// GET /////////////////////////////////
////////////////////////////////////////////////////////////////

/*
Get returns value for key.

If key exists:
- Move node to front (most recently used)
- Return value

Else:
- Return -1
*/
func (l *LRUCache) Get(key int) int {

	l.mu.Lock()
	defer l.mu.Unlock()

	if node, exists := l.cache[key]; exists {
		l.moveToFront(node)
		return node.value
	}

	return -1
}

////////////////////////////////////////////////////////////////
//////////////////////// PUT /////////////////////////////////
////////////////////////////////////////////////////////////////

/*
Put inserts or updates key.

If key exists:
- Update value
- Move to front

If key does not exist:
- If capacity full → evict LRU (tail.prev)
- Insert new node at front
*/
func (l *LRUCache) Put(key int, value int) {

	l.mu.Lock()
	defer l.mu.Unlock()

	// If key exists → update and move
	if node, exists := l.cache[key]; exists {
		node.value = value
		l.moveToFront(node)
		return
	}

	// If capacity exceeded → remove LRU
	if len(l.cache) >= l.capacity {

		lru := l.tail.prev
		l.removeNode(lru)
		delete(l.cache, lru.key)
	}

	// Insert new node
	newNode := &Node{
		key:   key,
		value: value,
	}

	l.addToFront(newNode)
	l.cache[key] = newNode
}

////////////////////////////////////////////////////////////////
//////////////////////// MAIN //////////////////////////////////
////////////////////////////////////////////////////////////////

func main() {

	cache := NewLRUCache(2)

	cache.Put(1, 100)
	cache.Put(2, 200)

	fmt.Println(cache.Get(1)) // 100

	cache.Put(3, 300) // evicts key 2

	fmt.Println(cache.Get(2)) // -1 (not found)

	cache.Put(4, 400) // evicts key 1

	fmt.Println(cache.Get(1)) // -1
	fmt.Println(cache.Get(3)) // 300
	fmt.Println(cache.Get(4)) // 400
}
