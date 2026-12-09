package auction

import "time"

type Status string

const (
	AuctionOngoing   Status = "Ongoing"
	AuctionFinished  Status = "Finished"
	AuctionCancelled Status = "Cancelled"
	AuctionExpired   Status = "Expired"
)

type AuctionID int64
type ItemID int64
type PlayerID int64
type Currency int64

type Auction struct {
	ID       AuctionID
	ItemID   ItemID
	SellerID PlayerID
	WinnerID *PlayerID //--Inicia con un puntero = nil --//
	//---Los precios se representan en enteros (Copper) equivalentes a centavos IRL--- //
	StartingPrice Currency
	BuyoutPrice   Currency
	CurrentPrice  Currency
	//-------------------//
	Status  Status
	EndTime time.Time
}
