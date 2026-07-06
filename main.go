package main

import (
	"fmt"
	"time"
)

func main() {
	client := NewClient(100,
		"localhost:7379",
		"localhost:7380",
		"localhost:7381",
	)

	client.StartHealthCheck(5 * time.Second)

	keys := []string{"product:1", "product:2", "product:3", "user:1", "order:1"}
	for _, key := range keys {
		node := client.ring.GetNode(key)
		fmt.Printf("%-12s → %s\n", key, node)
	}

	fmt.Println("\n--- Set/Get ---")
	client.Set("product:1", "iphone")
	client.Set("product:2", "macbook")
	client.Set("user:1", "alice")

	val, err := client.Get("product:1")
	fmt.Println("product:1 =", val, err)

	val, err = client.Get("product:2")
	fmt.Println("product:2 =", val, err)

	val, err = client.Get("user:1")
	fmt.Println("user:1 =", val, err)

	fmt.Println("\n--- Health Check Test ---")
	fmt.Println("Kill node 7380 now, then press Enter...")
	fmt.Scanln()

	val, err = client.Get("user:1")
	fmt.Println("user:1 =", val, err)
}
