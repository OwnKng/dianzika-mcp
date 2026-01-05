package collections

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	components "github.com/ownkng/dianzika/internal/cli-components"
	"github.com/ownkng/dianzika/internal/database"
)

type state struct {
	collections collectionsState
	collection  collectionState
}

type page int

var docStyle = lipgloss.NewStyle().Margin(1, 2)

type application struct {
	db       database.FlashCardStore
	page     page
	screen   int
	width    int
	height   int
	state    state
	err      error
	viewport viewport.Model
}

const (
	collectionsPage page = iota
	collectionPage
	characterPage
)

func CreateApplication() (application, error) {
	db, err := database.CreateStore()

	if err != nil {
		return application{}, err
	}

	app := application{
		db:     db,
		screen: 0,
		state: state{
			collections: collectionsState{
				collections: []database.PublicCollection{},
				table:       table.Model{},
				keys:        collectionsKeys,
				help:        help.New(),
			},
			collection: collectionState{
				cursor:     0,
				collection: database.PublicCollectionWithFlashcards{},
				keys:       collectionKeys,
				help:       help.New(),
			},
		},
	}

	app.InitalizeCollections()
	app.EnterCollections()

	return app, nil
}

func (m application) View() string {
	s := ""

	s += components.Heading.Render("电学卡 // 卡丛")
	s += "\n\n"

	switch m.page {

	case collectionsPage:
		s += m.ViewCollections()

	case collectionPage:
		s += m.ViewCollection()

	default:
		s += m.ViewCollections()
	}

	if m.err != nil {
		s += "\n\nError: " + m.err.Error()
	}

	return docStyle.Render(s)
}

func (m application) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)

	switch msg := msg.(type) {

	case tea.KeyMsg:
		switch msg.String() {
		case "q":
			return m, tea.Quit

		case "ctrl+c":
			return m, tea.Quit

		case "esc":
			return m.EnterCollections()
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		if m.height == 0 {
			m.viewport.YPosition = 0

		} else {
			m.viewport.Width = msg.Width

		}
	}

	switch m.page {

	case collectionsPage:
		m, cmd = m.UpdateCollections(msg)
		cmds = append(cmds, cmd)

	case collectionPage:
		m, cmd = m.UpdateCollection(msg)
		cmds = append(cmds, cmd)

	}

	m.viewport, cmd = m.viewport.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)

}

func (m application) Init() tea.Cmd {
	return nil
}

func (m application) SwitchPage(p page) application {
	m.page = p

	return m
}
