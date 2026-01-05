package collections

import (
	"errors"
	"strconv"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	components "github.com/ownkng/dianzika/internal/cli-components"
	"github.com/ownkng/dianzika/internal/database"
)

type collectionsState struct {
	table       table.Model
	collections []database.PublicCollection
	keys        collectionsKeyMap
	help        help.Model
}

func (m *application) InitalizeCollections() {
	collections, err := m.db.GetCollections()

	if err != nil {
		m.err = err
	}

	m.state.collections.collections = collections
	m.state.collections.table = components.CollectionsTable(collections)
	m.state.collections.table.Focus()

}

func (m *application) ViewCollections() string {
	help_view := m.state.collections.help.View(m.state.collections.keys)

	return lipgloss.JoinVertical(lipgloss.Top,
		m.state.collections.table.View(),
		help_view,
	)
}

func (m application) UpdateCollections(msg tea.Msg) (application, tea.Cmd) {
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)

	switch msg := msg.(type) {

	case tea.KeyMsg:
		if k := msg.String(); k == "enter" {
			i, err := strconv.Atoi(m.state.collections.table.SelectedRow()[0])

			if err != nil {
				m.err = errors.New("Unable to load character")
			} else {
				collection := m.state.collections.collections[i-1]
				return m.EnterCollection(collection.ID)
			}
		}

	case error:
		m.err = msg
		return m, nil
	}

	m.viewport, cmd = m.viewport.Update(msg)
	cmds = append(cmds, cmd)

	m.state.collections.table, cmd = m.state.collections.table.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m *application) EnterCollections() (application, tea.Cmd) {
	m.page = collectionsPage

	return *m, nil
}
