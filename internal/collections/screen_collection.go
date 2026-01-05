package collections

import (
	"github.com/charmbracelet/bubbles/help"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	components "github.com/ownkng/dianzika/internal/cli-components"
	"github.com/ownkng/dianzika/internal/database"
)

type collectionState struct {
	cursor     int
	collection database.PublicCollectionWithFlashcards
	keys       collectionKeyMap
	help       help.Model
}

func (m *application) ViewCollection() string {
	help_view := "\n\n" + m.state.collection.help.View(m.state.collection.keys)

	if len(m.state.collection.collection.Flashcards) == 0 {
		return lipgloss.JoinVertical(
			lipgloss.Top,
			components.Heading.Render(m.state.collection.collection.Name),
			components.SecondaryText.Render("没有中文卡"),
			help_view,
		)
	}
	active := m.state.collection.collection.Flashcards[m.state.collection.cursor]

	return lipgloss.JoinVertical(
		lipgloss.Top,
		components.Heading.Render(m.state.collection.collection.Name),
		components.Definition(active),
		components.Sentences(active.Sentences),
		components.Ticker(m.state.collection.cursor+1, len(m.state.collection.collection.Flashcards)),
		help_view,
	)
}

func (m application) UpdateCollection(msg tea.Msg) (application, tea.Cmd) {
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)

	switch msg := msg.(type) {

	case tea.KeyMsg:
		switch msg.String() {

		case "right":

			if m.state.collection.cursor == len(m.state.collection.collection.Flashcards)-1 {
				m.state.collection.cursor = 0
			} else {
				m.state.collection.cursor++
			}

		case "left":

			if m.state.collection.cursor == 0 {
				m.state.collection.cursor = len(m.state.collection.collection.Flashcards) - 1
			} else {
				m.state.collection.cursor--
			}

		case "x":
			active := m.state.collection.collection.Flashcards[m.state.collection.cursor]

			err := m.db.RemoveCardsFromCollection(m.state.collection.collection.ID, []string{active.ID})

			if err != nil {
				m.err = err
				return m, nil
			}

			updated := []database.FlashCardWithSentences{}

			for _, flashcard := range m.state.collection.collection.Flashcards {
				if flashcard.ID == active.ID {
					continue
				}

				updated = append(updated, flashcard)
			}

			m.state.collection.collection.Flashcards = updated

			if m.state.collection.cursor >= len(updated) && len(updated) > 0 {
				m.state.collection.cursor = len(updated) - 1
			}
		}

	case error:
		m.err = msg
		return m, nil
	}

	m.viewport, cmd = m.viewport.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m *application) EnterCollection(id string) (application, tea.Cmd) {
	m.page = collectionPage
	collection, err := m.db.GetCollection(id)

	if err != nil {
		m.err = err
	}

	m.state.collection.collection = collection
	m.state.collection.cursor = 0

	return *m, nil
}
