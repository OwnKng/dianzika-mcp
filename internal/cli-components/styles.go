package components

import (
	"github.com/charmbracelet/lipgloss"
)

var SecondaryText = lipgloss.NewStyle().Faint(true).Foreground(lipgloss.Color("#ededed"))

var PrimaryText = lipgloss.NewStyle().Foreground(lipgloss.Color("#ffffff"))

var Heading = lipgloss.NewStyle().
	Bold(true).
	Foreground(lipgloss.Color("#ffffff")).
	Margin(1, 0)

var Highlight = lipgloss.NewStyle().
	Bold(true).
	Background(lipgloss.Color("#5de4c7")).
	Foreground(lipgloss.Color("#000000")).
	PaddingLeft(1).
	PaddingRight(1)

var PaddingTop = lipgloss.NewStyle().PaddingTop(2)

var Borders = lipgloss.
	NewStyle().
	BorderStyle(lipgloss.NormalBorder()).
	BorderForeground(lipgloss.Color("240"))
