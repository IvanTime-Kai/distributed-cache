package main

import (
	"fmt"
	"hash/fnv"
	"sort"
	"sync"
)

type Ring struct {
	mu       sync.RWMutex
	nodes    []int          // sorted hash positions
	nodeMap  map[int]string // hash position → node address
	replicas int            // virtual nodes per real node
}

func NewRing(replicas int) *Ring {
	return &Ring{
		nodeMap:  make(map[int]string),
		replicas: replicas,
	}
}

func (r *Ring) AddNode(addr string) {
	r.mu.Lock()

	defer r.mu.Unlock()

	for i := 0; i < r.replicas; i++ {
		h := r.hash(fmt.Sprintf("%d:%s", i, addr))
		r.nodes = append(r.nodes, h)
		r.nodeMap[h] = addr
	}

	sort.Ints(r.nodes)
}

func (r *Ring) RemoveNode(addr string) {
	r.mu.Lock()

	defer r.mu.Unlock()

	for i := 0; i < r.replicas; i++ {
		h := r.hash(fmt.Sprintf("%d:%s", i, addr))

		delete(r.nodeMap, h)
		r.nodes = removeInt(r.nodes, h)
	}
}

func (r *Ring) GetNode(key string) string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if len(r.nodes) == 0 {
		return ""
	}

	h := r.hash(key)

	idx := sort.SearchInts(r.nodes, h)
	if idx == len(r.nodes) {
		idx = 0
	}

	return r.nodeMap[r.nodes[idx]]
}

func (r *Ring) hash(key string) int {
	h := fnv.New32a()
	h.Write([]byte(key))
	return int(h.Sum32() & 0x7fffffff)
}

func removeInt(slice []int, val int) []int {
	result := slice[:0]

	for _, v := range slice {
		if v != val {
			result = append(result, v)
		}
	}

	return result
}
