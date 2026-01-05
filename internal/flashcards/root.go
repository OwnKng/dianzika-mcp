package flashcards

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	components "github.com/ownkng/dianzika/internal/cli-components"
	"github.com/ownkng/dianzika/internal/database"
)

type state struct {
	vocab      vocabState
	character  chracterState
	collection collectionState
}

type page int

var docStyle = lipgloss.NewStyle().Margin(1, 2)

type application struct {
	db          database.FlashCardStore
	page        page
	screen      int
	width       int
	height      int
	state       state
	err         error
	keys        keyMap
	help        help.Model
	viewport    viewport.Model
	collections []database.PublicCollection
}

const (
	vocabPage page = iota
	characterPage
	collectionsPage
)

func NewApplication() (application, error) {
	db, err := database.CreateStore()

	if err != nil {
		return application{}, err
	}

	app := application{
		db:     db,
		screen: 0,
		state: state{
			vocab: vocabState{
				cursor: 0,
				vocab:  []database.FlashCardWithSentences{},
			},
			character: chracterState{
				character: database.FlashCardWithSentences{},
			},
			collection: collectionState{},
		},
		collections: []database.PublicCollection{},
		help:        help.New(),
		keys:        keys,
	}

	app.help.ShowAll = true

	app.InitalizeCollections()
	app.InitializeVocab()
	app.EnterVocab()

	return app, nil
}

func (m application) View() string {
	s := ""

	s += components.Heading.Render("电学卡 // 词典")
	s += "\n\n"

	switch m.page {

	case vocabPage:
		s += m.ViewVocab()

	case characterPage:
		s += m.ViewCharacter()

	case collectionsPage:
		s += m.ViewCollections()

	default:
		s += m.ViewVocab()
	}

	if m.err != nil {
		s += "\n\nError: " + m.err.Error()
	}

	help_view := m.help.View(m.keys)

	s += "\n\n\n" + help_view

	return docStyle.Render(s)
}

func (m application) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)

	switch msg := msg.(type) {

	case tea.KeyMsg:
		if k := msg.String(); k == "ctrl+c" {
			return m, tea.Quit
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

	case vocabPage:
		m, cmd = m.UpdateVocab(msg)
		cmds = append(cmds, cmd)

	case characterPage:
		m, cmd = m.UpdateCharacter(msg)
		cmds = append(cmds, cmd)

	case collectionsPage:
		m, cmd = m.UpdateCollections(msg)
		cmds = append(cmds, cmd)
	}

	m.viewport, cmd = m.viewport.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)

}

func (m application) Init() tea.Cmd {
	return nil
}
