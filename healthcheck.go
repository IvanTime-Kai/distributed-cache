package main

import (
	"log"
	"net"
	"time"
)

func (c *Client) StartHealthCheck(interval time.Duration) {
	go func() {
		for {
			time.Sleep(interval)
			for addr := range c.pools {
				c.checkNode(addr)
			}
		}
	}()
}

func (c *Client) checkNode(addr string) {
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	
	if err != nil {
		c.mu.Lock()
		defer c.mu.Unlock()
		if !c.downNodes[addr] {
			log.Printf("node %s is down, removing from ring", addr)
			c.ring.RemoveNode(addr)
			c.downNodes[addr] = true
		}
		return
	}
	conn.Close()

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.downNodes[addr] {
		log.Printf("node %s is back, adding to ring", addr)
		c.ring.AddNode(addr)
		delete(c.downNodes, addr)
	}
}
