package flashcards

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	components "github.com/ownkng/dianzika/internal/cli-components"
	"github.com/ownkng/dianzika/internal/database"
	"github.com/ownkng/dianzika/internal/selectinput"
)

type chracterState struct {
	Select    selectinput.Select
	character database.FlashCardWithSentences
}

func (m *application) ViewCharacter() string {
	return lipgloss.JoinVertical(
		lipgloss.Top,
		components.Definition(m.state.character.character),
		components.Sentences(m.state.character.character.Sentences),
		m.state.character.Select.View(),
	)
}

func (m application) UpdateCharacter(msg tea.Msg) (application, tea.Cmd) {
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			return m.EnterVocab()

		case "up":
			m.state.character.Select.Up()

		case "down":
			m.state.character.Select.Down()

		case "enter":
			selected := m.state.character.Select.GetSelected().Value

			if selected == "0" {
				return m.EnterVocab()
			}

			if selected == "1" {
				return m.EnterCollections()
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

func (m *application) EnterCharacter(character database.FlashCardWithSentences) (application, tea.Cmd) {
	m.page = characterPage

	m.state.character.character = character
	m.state.character.Select = selectinput.CreateSelect(
		[]selectinput.Item{
			{Label: "Go back", Value: "0"},
			{Label: "Add to collection", Value: "1"},
		},
	)

	return *m, nil
}
