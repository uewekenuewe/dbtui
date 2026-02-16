package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var docStyle = lipgloss.NewStyle().Margin(0, 0)

type item struct {
	query, desc string
	score int
}

func (i item) Title() string       { return i.query }
func (i item) Score() string       { return strconv.Itoa(i.score)}
func (i item) Description() string { return i.desc }
func (i item) FilterValue() string { return i.query }

type model struct {
	list list.Model
	textarea textarea.Model
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "enter" {
			currentItem := m.list.SelectedItem()
			m.textarea.SetValue(currentItem.FilterValue())
		}
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		//h, w := docStyle.GetFrameSize()
		m.list.SetSize(msg.Width, msg.Height)
		m.textarea.SetWidth(msg.Width)
		m.textarea.SetHeight(0)
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m model) View() string {
	//return docStyle.Render(m.list.View()) +"\n" + docStyle.Render(m.textarea.View())
	return fmt.Sprintf("%v\n%v",m.list.View(),m.textarea.View())
}

func checkError(err error) {
	if err != nil{
		panic(err)
	}
}

func lineToItem(line string)(item){
	line = strings.Replace(line,"\n","",-1)
	result := item{}
	s := strings.Split(line, ";")
	score , err := strconv.Atoi(s[1])
	checkError(err)
	result.query = s[0]
	result.score = score
	result.desc = ""
	return result
}

func readSql(fileName string)([]list.Item,error){
	result := []list.Item{}

    fileHandle, err := os.Open(fileName)
	checkError(err)
    defer fileHandle.Close()
    scanner := bufio.NewReader(fileHandle)
    for {
        textLine, err := scanner.ReadString('\n')
        if err == io.EOF {
            if len(textLine) != 0 {
				i := lineToItem(textLine)
				result = append(result,i)
            }
            break
        }
		checkError(err)
		i := lineToItem(textLine)
		result = append(result,i)
    }
    return result,nil
}

func main() {
	items , err := readSql("sqls")
	checkError(err)

	delegate := list.NewDefaultDelegate()
	delegate.SetHeight(1)
	delegate.ShowDescription = false
	model := model{list: list.New(items,delegate , 100, 100)}
	model.list.Title = "My Fave Things"


	textarea := textarea.New()
	textarea.Placeholder = "hallo hier"
	model.textarea = textarea

	p := tea.NewProgram(model, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}
