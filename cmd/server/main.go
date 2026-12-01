package main

import (
	"fmt"

	"github.com/nan-o1/go-auction-engine/internal/auction"
)

func main() {
	fmt.Println("Go Auction Engine starting...")
	player := auction.NewPlayer(1, "John Doe", 1000)
	fmt.Printf("Player created: %+v\n", player)
}
