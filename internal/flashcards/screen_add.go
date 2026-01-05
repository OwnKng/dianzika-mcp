package flashcards

import (
	"fmt"
	"strconv"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	components "github.com/ownkng/dianzika/internal/cli-components"
)

type collectionState struct {
	table         table.Model
	notifications []string
}

func (m *application) InitalizeCollections() {
	collections, err := m.db.GetCollections()

	if err != nil {
		m.err = err
	}

	m.collections = collections

	m.state.collection.table = components.CollectionsTable(collections)
}

func (m *application) ViewCollections() string {
	var notifications []string

	for _, notification := range m.state.collection.notifications {
		notifications = append(notifications, components.SecondaryText.Render(notification))
	}

	return lipgloss.JoinVertical(
		lipgloss.Top,
		components.Definition(m.state.character.character),
		components.Borders.MarginTop(2).Render(m.state.collection.table.View()),
		lipgloss.JoinVertical(lipgloss.Top, notifications...),
	)
}

func (m application) UpdateCollections(msg tea.Msg) (application, tea.Cmd) {
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)

	switch msg := msg.(type) {

	case tea.KeyMsg:
		switch msg.String() {

		case "enter":
			i, err := strconv.Atoi(m.state.collection.table.SelectedRow()[0])

			if err != nil {
				m.err = err
				return m, nil
			}

			collection := m.collections[i-1]

			err = m.db.AddCardsToCollection(collection.ID, []string{
				m.state.character.character.ID,
			})

			if err != nil {
				m.err = err
				return m, nil
			}

			m.state.collection.notifications = append(m.state.collection.notifications, fmt.Sprintf("%s added to collection %s", m.state.character.character.Chinese, collection.Name))

		case "esc":
			m.ExitCollections()
			return m.EnterVocab()

		}

	}

	m.state.collection.table, cmd = m.state.collection.table.Update(msg)
	cmds = append(cmds, cmd)

	m.viewport, cmd = m.viewport.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m *application) ExitCollections() (application, tea.Cmd) {
	m.state.collection.notifications = []string{}

	return *m, nil
}

func (m *application) EnterCollections() (application, tea.Cmd) {
	m.page = collectionsPage

	return *m, nil
}
