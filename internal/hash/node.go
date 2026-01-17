package hash

import (
	"fmt"
	"sync"
)

// Node represents an in-memory storage node.
type Node struct {
	mu sync.RWMutex

	name    string
	data    map[string][]byte
	counter int64
}

func NewNode(name string) *Node {
	return &Node{
		name: name,
		data: make(map[string][]byte),
	}
}

func (n *Node) Get(key string) ([]byte, error) {
	n.mu.RLock()
	defer n.mu.RUnlock()

	n.counter++

	val, exists := n.data[key]
	if !exists {
		return nil, fmt.Errorf("key not found %s: ", key)
	}

	return val, nil
}

func (n *Node) Set(key string, value []byte) {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.data[key] = value
}

func (n *Node) Delete(key string) bool {
	n.mu.Lock()
	defer n.mu.Unlock()

	if _, exists := n.data[key]; exists {
		delete(n.data, key)
		return true
	}
	return false
}

func (n *Node) Size() int {
	n.mu.RLock()
	defer n.mu.RUnlock()

	return len(n.data)
}

func (n *Node) Storage() int {
	return n.Size()
}

// GetCounter returns hit counter for stats.
func (n *Node) GetCounter() int64 {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.counter
}
