package hash

import (
	"crypto/md5"
	"encoding/binary"
	"sort"
	"strconv"
	"sync"

	"github.com/spaolacci/murmur3"
)

type HashAlgorithm int

const (
	MurmurHash HashAlgorithm = iota
	MD5Hash
)

func (h HashAlgorithm) String() string {
	switch h {
	case MurmurHash:
		return "Currently using 'MurmurHash' hashing algorithm"
	case MD5Hash:
		return "Currently using 'MD5Hash' hashing algorithm"
	default:
		return "Hashing algorithm not recognized"
	}
}

type ConsistentHashRing struct {
	mu sync.RWMutex

	ring       map[uint32]string
	sortedKeys []uint32
	replicas   int

	algorithm HashAlgorithm
}

func NewConsistentHashRing(replicas int, algorithm HashAlgorithm) *ConsistentHashRing {
	if replicas <= 0 {
		replicas = 160 // Industry standard (Cassandra and the rest do this.)
	}

	return &ConsistentHashRing{
		ring:       make(map[uint32]string),
		sortedKeys: make([]uint32, 0),
		replicas:   replicas,

		algorithm: algorithm,
	}
}

func (c *ConsistentHashRing) getHash(value string) uint32 {
	switch c.algorithm {
	case MurmurHash:
		return murmur3.Sum32([]byte(value))
	case MD5Hash:
		hash := md5.Sum([]byte(value))
		return uint32(binary.BigEndian.Uint32(hash[:4]))
	default:
		return murmur3.Sum32([]byte(value))
	}
}

func (c *ConsistentHashRing) AddNode(node string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i := 0; i < c.replicas; i++ {
		virtualNode := node + "#" + strconv.Itoa(i)
		replicaKey := c.getHash(virtualNode)

		c.ring[replicaKey] = node
		c.sortedKeys = append(c.sortedKeys, replicaKey)
	}

	sort.Slice(c.sortedKeys, func(i, j int) bool {
		return c.sortedKeys[i] < c.sortedKeys[j]
	})
}

func (c *ConsistentHashRing) RemoveNode(node string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i := 0; i < c.replicas; i++ {
		virtualNode := node + "#" + strconv.Itoa(i)
		replicaKey := c.getHash(virtualNode)
		delete(c.ring, replicaKey)

		idx := sort.Search(len(c.sortedKeys), func(j int) bool {
			return c.sortedKeys[j] >= replicaKey
		})
		if idx < len(c.sortedKeys) && c.sortedKeys[idx] == replicaKey {
			c.sortedKeys = append(c.sortedKeys[:idx], c.sortedKeys[idx+1:]...)
		}
	}
}

// GetNode returns the node for a given key
func (c *ConsistentHashRing) GetNode(key string) string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if len(c.ring) == 0 {
		return ""
	}

	hashValue := c.getHash(key)
	idx := sort.Search(len(c.sortedKeys), func(i int) bool {
		return c.sortedKeys[i] >= hashValue
	})

	if idx == len(c.sortedKeys) {
		idx = 0
	}

	return c.ring[c.sortedKeys[idx]]
}

func (c *ConsistentHashRing) GetNodes() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	nodeSet := make(map[string]bool)
	for _, node := range c.ring {
		nodeSet[node] = true
	}

	nodes := make([]string, 0, len(nodeSet))
	for node := range nodeSet {
		nodes = append(nodes, node)
	}
	return nodes
}

func (c *ConsistentHashRing) GetReplicas() int {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.replicas
}

func (c *ConsistentHashRing) GetAlgorithm() HashAlgorithm {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.algorithm
}
