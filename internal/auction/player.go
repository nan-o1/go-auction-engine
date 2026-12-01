package auction

type Player struct {
	ID   int
	Name string
	Gold int
}

func NewPlayer(id int, name string, gold int) *Player {
	return &Player{
		ID:   id,
		Name: name,
		Gold: gold,
	}
}
