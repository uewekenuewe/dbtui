package main

// A simple program demonstrating the text input component from the Bubbles
// component library.

import (
	"fmt"
	//"log"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
    "database/sql"
    _ "github.com/glebarez/go-sqlite"
)

// zoxside repo
// https://github.com/ajeetdsouza/zoxide/blob/main/src/db/mod.rs
// maybe we can use a mix using autocomplete and suggestions
// have a window of last three quies and last three results
// track every query with you if you display it you can write it to disk just to
// have it for later 

var queries []string 

func main() {
    // Connect to the SQLite database
    db, err := sql.Open("sqlite", "./database/example.db")
    if err != nil {
        fmt.Println(err)
        return
    }

    defer db.Close()
    fmt.Println("Connected to the SQLite database successfully.")

    // Get the version of SQLite
    var sqliteVersion string
    err = db.QueryRow("select sqlite_version()").Scan(&sqliteVersion)
    if err != nil {
        fmt.Println(err)
        return
    }

	rows, err := db.Query("select * from customer")
	if err != nil {
			fmt.Println(err)
	}else{
		fmt.Println(rows.Columns())
		fmt.Printf("rows: %v\n", rows)
		cnt := 0
		for rows.Next() {
			cnt += 1
		}
		
		fmt.Println(cnt)
	}

    fmt.Println(sqliteVersion)
}
//	p := tea.NewProgram(initialModel())
//	if _, err := p.Run(); err != nil {
//		log.Fatal(err)
//	}

type (
	errMsg error
)

type model struct {
	textInput textinput.Model
	textQuery textarea.Model
	textOutput textarea.Model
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

    tq  := textarea.New()
	for _,s := range queries{
		tq.InsertString(s+"\n")
	}

    to  := textarea.New()
	to.SetValue(" \n")

	return model{
		textInput: ti,
		textQuery: tq,
		textOutput: to,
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
		case tea.KeyEnter:
			m.textOutput.SetValue(m.textInput.Value())
		case tea.KeyCtrlC, tea.KeyEsc:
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
		m.textQuery.View(),
		m.textOutput.View(),
		"(esc to quit)",
	) + "\n"
}

