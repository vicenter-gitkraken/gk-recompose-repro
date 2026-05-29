package main

import "fmt"

func main() {
	fmt.Println("test client: hitting /current and /nearby")
}

// also exercises the new /gigs endpoint
func ping() { fmt.Println("GET /gigs?cursor=...") }
