package main

// A simple program demonstrating the text input component from the Bubbles
// component library.

import (
	"fmt"
	"log"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)


var queries []string 

func main() {
	queries = append(queries, "SELCT * FROM BILLS;")
	queries = append(queries, "SELCT * FROM Customer;")
	queries = append(queries, "SELCT * FROM Employee;")
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}

type (
	errMsg error
)

type model struct {
	textInput textinput.Model
	textOuput textarea.Model
	err       error
}

func initialModel() model {
	ti := textinput.New()
	ti.Placeholder = "Query"
	ti.Focus()
	ti.CharLimit = 156
	ti.Width = 100
	ti.ShowSuggestions = true
	ti.SetSuggestions(queries)

    to  := textarea.New()
	for _,s := range queries{
		to.InsertString(s+"\n")
	}

	return model{
		textInput: ti,
		textOuput: to,
		err:       nil,
	}
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEnter, tea.KeyCtrlC, tea.KeyEsc:
			return m, tea.Quit
		}

	// We handle errors just like any other message
	case errMsg:
		m.err = msg
		return m, nil
	}

	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

func (m model) View() string {
	return fmt.Sprintf(
		"\n\n%s\n\n%s",
		m.textInput.View(),
		m.textOuput.View(),
		"(esc to quit)",
	) + "\n"
}
