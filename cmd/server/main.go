package main

import (
	"fmt"

	"github.com/nan-o1/go-auction-engine/internal/auction"
)

func main() {
	saldos := []auction.Currency{1000, -100, 0, -500}
	fmt.Println("Go Auction Engine starting...")
	for i, saldo := range saldos {
		player, err := auction.NewPlayer(auction.PlayerID(i), "Pedro", saldo)
		if err != nil {
			fmt.Println(err)
		} else {
			fmt.Printf("Player created: %+v\n", player)
		}
	}

}
