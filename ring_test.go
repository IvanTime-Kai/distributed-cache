package main

import (
	"fmt"
	"testing"
)

func TestRing_GetNode(t *testing.T) {
	r := NewRing(100)

	r.AddNode("node1:6379")
	r.AddNode("node2:6379")
	r.AddNode("node3:6379")

	node := r.GetNode("product:1")
	for i := 0; i < 10; i++ {
		if r.GetNode("product:1") != node {
			t.Error("same key should return same node")
		}
	}
}

func TestRing_Distribution(t *testing.T) {
	r := NewRing(100)

	r.AddNode("node1:6379")
	r.AddNode("node2:6379")
	r.AddNode("node3:6379")

	counts := map[string]int{}

	for i := 0; i < 1000; i++ {
		node := r.GetNode(fmt.Sprintf("key:%d", i))
		counts[node]++
	}

	for node, count := range counts {
		t.Logf("%s → %d keys (%.1f%%)", node, count, float64(count)/10)
	}
}

func TestRing_Remap(t *testing.T) {
	r := NewRing(100)

	r.AddNode("node1:6379")
	r.AddNode("node2:6379")
	r.AddNode("node3:6379")

	before := map[string]string{}

	for i := 0; i < 1000; i++ {
		key := fmt.Sprintf("key:%d", i)
		before[key] = r.GetNode(key)
	}

	r.AddNode("node4:6379")

	remapped := 0
	for i := 0; i < 1000; i++ {
		key := fmt.Sprintf("key:%d", i)
		if r.GetNode(key) != before[key] {
			remapped++
		}
	}

	t.Logf("remapped: %d/1000 (%.1f%%)", remapped, float64(remapped)/10)
}
