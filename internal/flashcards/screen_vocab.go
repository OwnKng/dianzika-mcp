package flashcards

import (
	"errors"
	"strconv"
	"unicode"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	components "github.com/ownkng/dianzika/internal/cli-components"
	"github.com/ownkng/dianzika/internal/database"
)

type vocabState struct {
	textInput textinput.Model
	vocab     []database.FlashCardWithSentences
	table     table.Model
	cursor    int
}

func detectedLanguage(search_term string) string {
	if len(search_term) == 0 {
		return "english"
	}

	first_rune := []rune(search_term)[0]

	is_chinese := unicode.Is(unicode.Han, first_rune)

	if is_chinese {
		return "chinese"
	}

	return "english"

}

func (m *application) ViewVocab() string {
	input_styles := "Search vocab \n\n" + components.Borders.Padding(1, 2).Render(m.state.vocab.textInput.View())

	if len(m.state.vocab.vocab) == 0 {
		return lipgloss.JoinVertical(
			lipgloss.Top,
			input_styles,

			components.SecondaryText.MarginTop(2).Render("Awaiting search"),
		)
	}

	return lipgloss.JoinVertical(
		lipgloss.Top,
		input_styles,
		components.Borders.MarginTop(2).Render(m.state.vocab.table.View()),
	)
}

func (m application) UpdateVocab(msg tea.Msg) (application, tea.Cmd) {
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)

	switch msg := msg.(type) {

	case tea.KeyMsg:
		switch msg.String() {
		case "enter":

			if m.state.vocab.cursor == 0 {
				search_term := m.state.vocab.textInput.Value()

				language := detectedLanguage(search_term)

				var vocab []database.FlashCardWithSentences
				var err error

				if language == "english" {
					vocab, err = m.db.SearchEnglish(search_term)
				}

				if language == "chinese" {
					vocab, err = m.db.SearchChinese(search_term)
				}

				if err != nil {
					m.err = err
				}

				m.state.vocab.vocab = vocab
				t := components.VocabTable(vocab)
				m.state.vocab.table = t

			}

			if m.state.vocab.cursor == 1 && len(m.state.vocab.vocab) > 0 {
				i, err := strconv.Atoi(m.state.vocab.table.SelectedRow()[0])

				if err != nil {
					m.err = errors.New("Unable to load character")
				} else {
					character := m.state.vocab.vocab[i-1]
					return m.EnterCharacter(character)
				}

			}

		case "tab":
			if m.state.vocab.cursor >= 1 {
				m.state.vocab.cursor = 0
			} else {
				m.state.vocab.cursor++
			}

			if m.state.vocab.cursor == 0 {
				m.state.vocab.table.Blur()
				m.state.vocab.textInput.Focus()
			}

			if m.state.vocab.cursor == 1 {
				m.state.vocab.textInput.Blur()
				m.state.vocab.table.Focus()
			}
		}

	case error:
		m.err = msg
		return m, nil
	}

	m.viewport, cmd = m.viewport.Update(msg)
	cmds = append(cmds, cmd)

	m.state.vocab.textInput, cmd = m.state.vocab.textInput.Update(msg)
	cmds = append(cmds, cmd)

	m.state.vocab.table, cmd = m.state.vocab.table.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m *application) InitializeVocab() application {
	ti := textinput.New()
	ti.Placeholder = ""
	ti.Focus()
	ti.CharLimit = 156
	ti.Width = 40

	m.state.vocab.textInput = ti

	return *m
}

func (m *application) EnterVocab() (application, tea.Cmd) {
	m.page = vocabPage

	return *m, nil
}
