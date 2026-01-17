package store

import (
	"sync"

	"github.com/Bbanks14/Quorix/internal/hash"
)

// DistributedKVStore is the main store.
type DistributedKVStore struct {
	mu sync.RWMutex

	hashRing *hash.ConsistentHashRing
	nodes    map[string]*hash.Node
}

func NewDistributedKVStore(replicas int, algorithm hash.HashAlgorithm) *DistributedKVStore {
	return &DistributedKVStore{
		hashRing: hash.NewConsistentHashRing(replicas, algorithm),
		nodes:    make(map[string]*hash.Node),
	}
}

// GetHashRing returns the hash ring for network server
func (d *DistributedKVStore) GetHashRing() *hash.ConsistentHashRing {
	return d.hashRing
}

func (d *DistributedKVStore) AddNode(nodeName string) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if _, exists := d.nodes[nodeName]; exists {
		return
	}

	d.nodes[nodeName] = hash.NewNode(nodeName)
	d.hashRing.AddNode(nodeName)
}

func (d *DistributedKVStore) RemoveNode(nodeName string) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if _, exists := d.nodes[nodeName]; !exists {
		return
	}

	delete(d.nodes, nodeName)
	d.hashRing.RemoveNode(nodeName)
}

func (d *DistributedKVStore) Get(key string) (string, bool) {
	nodeName := d.hashRing.GetNode(key)
	if nodeName == "" {
		return "", false
	}

	d.mu.RLock()
	node, exists := d.nodes[nodeName]
	defer d.mu.RUnlock()

	if !exists {
		return "", false
	}

	value, err := node.Get(key)
	if err != nil {
		return "", false
	}
	return string(value), true
}

func (d *DistributedKVStore) Set(key, value string) bool {
	nodeName := d.hashRing.GetNode(key)
	if nodeName == "" {
		return false
	}

	d.mu.RLock()
	node, exists := d.nodes[nodeName]
	d.mu.RUnlock()

	if !exists {
		return false
	}

	node.Set(key, []byte(value))

	return true
}

func (d *DistributedKVStore) Delete(key string) bool {
	nodeName := d.hashRing.GetNode(key)
	if nodeName == "" {
		return false
	}

	d.mu.RLock()
	node, exists := d.nodes[nodeName]
	d.mu.RUnlock()

	if !exists {
		return false
	}

	return node.Delete(key)
}

func (d *DistributedKVStore) GetStats() map[string]interface{} {
	d.mu.RLock()
	defer d.mu.RUnlock()

	nodeStats := make([]map[string]interface{}, 0)
	totalKeys := 0

	for name, node := range d.nodes {
		size := node.Size()
		totalKeys += size
		nodeStats = append(nodeStats, map[string]interface{}{
			"name":      name,
			"keys":      size,
			"hit_count": node.GetCounter(),
		})
	}

	return map[string]interface{}{
		"total_nodes":    len(d.nodes),
		"total_keys":     totalKeys,
		"hash_algorithm": d.hashRing.GetAlgorithm().String(),
		"virtual_nodes":  d.hashRing.GetReplicas(),
		"nodes":          nodeStats,
	}
}
