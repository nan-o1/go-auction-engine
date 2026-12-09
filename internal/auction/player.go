package auction

import (
	"errors"
)

type Player struct {
	ID      PlayerID
	Name    string
	Balance Currency
}

func NewPlayer(id PlayerID, name string, balance Currency) (*Player, error) {
	if balance < 0 {
		return nil, errors.New("balance insuficiente")
	}
	return &Player{
		ID:      id,
		Name:    name,
		Balance: balance,
	}, nil

}
