package game

import (
	"fmt"
	"strconv"
	"github.com/asphaltbuffet/scoundrel/pkg/deck"
	tea "github.com/charmbracelet/bubbletea"
)

const (
	maxLife = 20
	initialRoom = 0
)

type Game struct {
	Deck deck.Deck
	Life int
	Room int
	Weapon []deck.Card
}

func NewGame() *Game {
	return &Game{
		Deck: deck.NewDeck(),
		Life: maxLife,
		Room: initialRoom,
		Weapon: []deck.Card{deck.Card{}},
	}
}

func (g *Game) Play() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("That's an error: %v", err)
	}
}

func (g *Game) Fight(c *deck.Card) {
	if g.Weapon[0].Value == 0 {
		// there is no weapon
		g.FightBarehanded(c)
	} else {
		g.FightWithWeapon(c)
	}
}

func (g *Game) FightBarehanded(c *deck.Card) {
	g.Life -= c.Value
}

func (g *Game) FightWithWeapon(c *deck.Card) {
	weaponPower := g.Weapon[0].Value

	slain := len(g.Weapon) - 1

	if slain > 0 && g.Weapon[len(g.Weapon) - 1].Value < c.Value {
		// can't use weapon on monster stronger than last slain
		g.FightBarehanded(c)
		return
	}

	damage := c.Value - weaponPower
	if damage > 0 {
		g.Life -= damage
	}

	// add slain monster to end of weapon stack
	g.Weapon = append(g.Weapon, *c)
}

type model struct {
	game *Game
	room []deck.Card
	status string
}

func initialModel() model {
	return model{
		game: NewGame(),
		room: make([]deck.Card, 4),
		status: "",
	}
}

func (m model) Init() tea.Cmd {
	m.room[0] = m.game.Deck[0]
	m.room[1] = m.game.Deck[1]
	m.room[2] = m.game.Deck[2]
	m.room[3] = m.game.Deck[3]
	m.game.Deck = m.game.Deck[4:]
	m.game.Weapon = []deck.Card{deck.Card{}}
	m.game.Room = 1

	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		// abandon room
		case "a":
			if m.room[0].Value != 0 && m.room[1].Value != 0 && m.room[2].Value != 0 && m.room[3].Value != 0 {
				// TODO: see if any cards need to be put back into deck at bottom
				m.game.Deck = append(m.game.Deck, m.room[0], m.room[1], m.room[2], m.room[3])
				m.room[0] = m.game.Deck[0]
				m.room[1] = m.game.Deck[1]
				m.room[2] = m.game.Deck[2]
				m.room[3] = m.game.Deck[3]
				m.game.Deck = m.game.Deck[4:]
				m.game.Room++
			}

		// activate cards in room
		case "1", "2", "3", "4":
			idx, _ := strconv.Atoi(msg.String())
			idx--
			c := m.room[idx]
			switch c.Suite {
			case deck.Heart:
				m.game.Life += c.Value
				if m.game.Life > 20 {
					m.game.Life = 20
				}
				m.status = "POTION USED"
			case deck.Diamond:
				// replace weapon and all monsters on it
				m.game.Weapon = []deck.Card{c}
				m.status = "NEW WEAPON"
			case deck.Spade, deck.Club:
				m.game.Fight(&c)
				m.status = "ATTACK!"
			}

			m.room[idx] = deck.Card{}

		}
	}

	if m.game.Life <= 0 {
		m.status = "You are died"
		return m, tea.Quit
	}

	var entityCount = 0
	for _, c := range m.room {
		if c.Value > 0 {
			entityCount++
		}
	}

	if entityCount == 1 {
		// refill slots and mark as next room
		for i, c := range m.room {
			if c.Value == 0 && len(m.game.Deck) > 0 {
				m.room[i] = m.game.Deck[0]
				m.game.Deck = m.game.Deck[1:]
			}
		}

		m.game.Room++
	}

	if entityCount == 0 && len(m.game.Deck) == 0 {
		m.status= "You WIN!"
		return m, tea.Quit
	}

	return m, nil
}

func (m model) View() string {
	// header
	s := "Scoundrel\n\n"

	s += fmt.Sprintf("Room %2d     Life: %2d     Cards Remaining: %2d",m.game.Room, m.game.Life, len(m.game.Deck))
	s += fmt.Sprintf("\n%3s   %3s   %3s   %3s", m.room[0].GetName(), m.room[1].GetName(), m.room[2].GetName(), m.room[3].GetName())
	s += fmt.Sprintf("\nWeapon: |%3s|", m.game.Weapon[0].GetName())
	if len(m.game.Weapon) > 1 {
		s += fmt.Sprintf("||%3s|", m.game.Weapon[len(m.game.Weapon)-1].GetName())
	}
	s += fmt.Sprintf("\n%s", m.status)

	// footer
	s += "\nq: quit  |  a: abandon room  |  1/2/3/4: select card\n"

	return s
}
