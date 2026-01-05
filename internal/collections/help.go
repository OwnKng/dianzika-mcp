package collections

import (
	"github.com/charmbracelet/bubbles/key"
)

// _ Collection screen
type collectionKeyMap struct {
	Left   key.Binding
	Right  key.Binding
	Quit   key.Binding
	X      key.Binding
	Escape key.Binding
}

func (k collectionKeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Left, k.Right, k.X, k.Escape, k.Quit}
}

func (k collectionKeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Left, k.Right, k.X}, // first column
		{k.Quit},               // second column
	}
}

var collectionKeys = collectionKeyMap{
	Left: key.NewBinding(
		key.WithKeys("left"),
		key.WithHelp("←", "Prev"),
	),
	Right: key.NewBinding(
		key.WithKeys("right"),
		key.WithHelp("→", "Next"),
	),
	X: key.NewBinding(
		key.WithKeys("x"),
		key.WithHelp("x", "Remove flashcard"),
	),
	Escape: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("esc", "back"),
	),
	Quit: key.NewBinding(
		key.WithKeys("ctrl+c"),
		key.WithHelp("ctrl+c", "quit"),
	),
}

//_ Collections screen

type collectionsKeyMap struct {
	Select key.Binding
	Up     key.Binding
	Down   key.Binding
	Quit   key.Binding
}

func (k collectionsKeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Select, k.Up, k.Down, k.Quit}
}

func (k collectionsKeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Select},     // first column
		{k.Up, k.Down}, // second column
		{k.Quit},       // third column
	}
}

var collectionsKeys = collectionsKeyMap{
	Select: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "select"),
	),
	Up: key.NewBinding(
		key.WithKeys("up", "k"),
		key.WithHelp("↑", "move up"),
	),
	Down: key.NewBinding(
		key.WithKeys("down", "j"),
		key.WithHelp("↓", "move down"),
	),
	Quit: key.NewBinding(
		key.WithKeys("ctrl+c"),
		key.WithHelp("ctrl+c", "quit"),
	),
}
