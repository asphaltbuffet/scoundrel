package deck

import (
	"strconv"
	"math/rand"
)

// create deck as slice of cards that hold value, suite, etc.
type Card struct {
	Suite Suite
	Value int
	Short string
}

type Deck []Card

type Suite int
const(
	Club Suite = iota
	Spade
	Diamond
	Heart
)

func (c *Card) GetName() string {
	if c.Value == 0 {
		return "N/A"
	}

	var name string
	switch c.Value {
	case 14:
		name = "A"
	case 13:
		name = "K"
	case 12:
		name = "Q"
	case 11:
		name = "J"
	default:
		name = strconv.Itoa(c.Value)
	}

	switch c.Suite {
	case Club:
		name += "♣"
	case Spade:
		name += "♠"
	case Heart:
		name += "♥"
	case Diamond:
		name += "♦"
	}

	return name
}

func NewDeck() Deck {
	// no jokers, red aces, red face cards
	var d = Deck{
		Card{Suite: Heart, Value: 10},
		Card{Suite: Heart, Value: 9 },
		Card{Suite: Heart, Value: 8 },
		Card{Suite: Heart, Value: 7 },
		Card{Suite: Heart, Value: 6 },
		Card{Suite: Heart, Value: 5 },
		Card{Suite: Heart, Value: 4 },
		Card{Suite: Heart, Value: 3 },
		Card{Suite: Heart, Value: 2 },

		Card{Suite: Diamond, Value: 10},
		Card{Suite: Diamond, Value: 9},
		Card{Suite: Diamond, Value: 8},
		Card{Suite: Diamond, Value: 7},
		Card{Suite: Diamond, Value: 6},
		Card{Suite: Diamond, Value: 5},
		Card{Suite: Diamond, Value: 4},
		Card{Suite: Diamond, Value: 3},
		Card{Suite: Diamond, Value: 2},

		Card{Suite: Club, Value: 14},
		Card{Suite: Club, Value: 13},
		Card{Suite: Club, Value: 12},
		Card{Suite: Club, Value: 11},
		Card{Suite: Club, Value: 10},
		Card{Suite: Club, Value: 9},
		Card{Suite: Club, Value: 8},
		Card{Suite: Club, Value: 7},
		Card{Suite: Club, Value: 6},
		Card{Suite: Club, Value: 5},
		Card{Suite: Club, Value: 4},
		Card{Suite: Club, Value: 3},
		Card{Suite: Club, Value: 2},

		Card{Suite: Spade, Value: 14},
		Card{Suite: Spade, Value: 13},
		Card{Suite: Spade, Value: 12},
		Card{Suite: Spade, Value: 11},
		Card{Suite: Spade, Value: 10},
		Card{Suite: Spade, Value: 9},
		Card{Suite: Spade, Value: 8},
		Card{Suite: Spade, Value: 7},
		Card{Suite: Spade, Value: 6},
		Card{Suite: Spade, Value: 5},
		Card{Suite: Spade, Value: 4},
		Card{Suite: Spade, Value: 3},
		Card{Suite: Spade, Value: 2},
	}

	rand.Shuffle(len(d), func(i,j int) {
		d[i], d[j] = d[j], d[i]
	})
	return d
}
