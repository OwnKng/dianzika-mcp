package selectinput

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

var subduedColor = lipgloss.AdaptiveColor{Light: "#9B9B9B", Dark: "#5C5C5C"}

var StatusBar = lipgloss.
	NewStyle().
	Foreground(lipgloss.AdaptiveColor{Light: "#A49FA5", Dark: "#ffffff"})

var StatusEmpty = lipgloss.
	NewStyle().
	Foreground(subduedColor).
	BorderForeground(lipgloss.Color("#ffffff"))

type Select struct {
	Cursor int
	Items  []Item
	focus  bool
}

type Item struct {
	Label string
	Value string
}

func CreateSelect(items []Item) Select {
	return Select{
		Cursor: 0,
		Items:  items,
		focus:  true,
	}
}

func (i *Select) GetSelected() Item {
	return i.Items[i.Cursor]
}

func (i *Select) SetCursor(cursor int) {
	i.Cursor = cursor
}

func Focus(i *Select) {
	i.focus = true
}

func Blur(i *Select) {
	i.focus = false
}

func (i *Select) Up() {
	if i.focus == false {
		return
	}

	if i.Cursor == 0 {
		i.Cursor = len(i.Items) - 1
		return
	}

	i.Cursor--
}

func (i *Select) Down() {
	if i.focus == false {
		return
	}

	if i.Cursor == len(i.Items)-1 {
		i.Cursor = 0
		return
	}

	i.Cursor++
}

func (input *Select) View() string {
	// Print out the items
	s := ""

	for i, item := range input.Items {
		cursor := " "

		if input.Cursor == i {
			cursor = ">"
			s += fmt.Sprintf("%s\n", StatusBar.Render(cursor, " ", StatusBar.Render(item.Label)))
		} else {
			s += fmt.Sprintf("%s\n", StatusEmpty.Render(cursor, " ", item.Label))
		}

	}

	return s
}
