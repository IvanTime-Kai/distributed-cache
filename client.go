package main

import (
	"bufio"
	"fmt"
	"sync"
)

type Client struct {
	ring      *Ring
	pools     map[string]*Pool // addr -> pool
	downNodes map[string]bool
	mu        sync.Mutex
}

func NewClient(replicas int, nodes ...string) *Client {
	r := NewRing(replicas)
	pools := make(map[string]*Pool)

	for _, node := range nodes {
		r.AddNode(node)
		pools[node] = NewPool(node, 10) // 10 connection each node
	}

	return &Client{ring: r, pools: pools, downNodes: map[string]bool{}}
}

func (c *Client) Set(key, value string) error {
	node := c.ring.GetNode(key)

	if node == "" {
		return fmt.Errorf("no node available")
	}

	conn, err := c.pools[node].Get()
	if err != nil {
		return err
	}

	defer c.pools[node].Put(conn)

	_, err = fmt.Fprintf(conn, "SET %s %s\r\n", key, value)
	return err
}

func (c *Client) Get(key string) (string, error) {
	node := c.ring.GetNode(key)

	if node == "" {
		return "", fmt.Errorf("no node available")
	}

	conn, err := c.pools[node].Get()
	if err != nil {
		return "", err
	}

	defer c.pools[node].Put(conn)

	fmt.Fprintf(conn, "GET %s\r\n", key)

	scanner := bufio.NewScanner(conn)

	if scanner.Scan() {
		return scanner.Text(), nil
	}

	if err := scanner.Err(); err != nil {
		return "", err
	}

	return "", fmt.Errorf("empty response")
}
