package components

import (
	"strconv"
	"time"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/lipgloss"

	"github.com/ownkng/dianzika/internal/database"
)

var (
	highlighted_style = lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Bold(true)
)

func formatTime(t time.Time) string {
	return t.Format("01 Jan 2006 15:04")
}

func CollectionsTable(collections []database.PublicCollection) table.Model {
	columns := []table.Column{
		{Title: "#", Width: 5},
		{Title: "卡丛", Width: 25},
		{Title: "Created", Width: 25},
		{Title: "# 卡", Width: 10},
	}

	rows := []table.Row{}

	for i, collection := range collections {

		rows = append(rows, table.Row{strconv.Itoa(i + 1), collection.Name, formatTime(collection.CreatedAt), strconv.Itoa(collection.Flashcards)})
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithHeight(7),
		table.WithFocused(true),
	)

	// Styles
	s := table.DefaultStyles()

	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(false)

	s.Selected = s.Selected.
		Foreground(lipgloss.Color("#000000")).
		Background(lipgloss.Color("#ffffff")).
		Bold(false)

	t.SetStyles(s)

	return t
}

func VocabTable(flashcards []database.FlashCardWithSentences) table.Model {
	columns := []table.Column{
		{Title: "#", Width: 8},
		{Title: "汉子", Width: 8},
		{Title: "拼音", Width: 10},
		{Title: "英文", Width: 16},
	}

	rows := []table.Row{}

	for i, val := range flashcards {
		rows = append(rows, table.Row{strconv.FormatInt(int64(i+1), 10), val.Chinese, val.Pinyin, val.English})
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
	)

	// Styles
	s := table.DefaultStyles()

	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(false)

	s.Selected = s.Selected.
		Foreground(lipgloss.Color("#000000")).
		Background(lipgloss.Color("#ffffff")).
		Bold(false)

	t.SetStyles(s)

	return t
}

func Definition(definition database.FlashCardWithSentences) string {
	return lipgloss.JoinHorizontal(
		0.2,
		Highlight.Padding(0, 2).Render(definition.Chinese),
		PrimaryText.Padding(0, 2).Render(definition.Pinyin),
		SecondaryText.Padding(0, 2).Render(definition.English),
	)
}

func Sentences(sentences []database.FlashcardSentence) string {
	var s []string

	s = append(s, Heading.Render("例如句子"))

	for _, sentence := range sentences {
		s = append(s, lipgloss.JoinVertical(
			lipgloss.Top,
			PrimaryText.Render(sentence.Chinese),
			SecondaryText.
				MarginBottom(1).
				Render(sentence.English),
		),
		)
	}

	return lipgloss.JoinVertical(lipgloss.Top, s...)
}

func Ticker(i int, length int) string {
	return lipgloss.JoinHorizontal(
		lipgloss.Left,
		PrimaryText.Render(strconv.Itoa(i)),
		SecondaryText.Render(" of "),
		PrimaryText.Render(strconv.Itoa(length)),
	)
}
