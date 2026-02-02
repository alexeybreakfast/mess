package main 

import (
	"fmt"
	"os"
	
	"strings"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	//"github.com/charmbracelet/lipgloss"
)

type model struct {
	input			textinput.Model
	messages	[]string
}

func initialModel() model {
	ti := textinput.New()
	ti.Placeholder = "Vasab maboy..."
	ti.Focus()
	return model{
		input:		ti,
		messages:	[]string{},
	}
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)

	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		switch keyMsg.Type {
		case tea.KeyCtrlC:
			return m, tea.Quit
		case tea.KeyEnter:
			m.messages = append(m.messages, m.input.Value())
			m.input.SetValue("")
			return m, cmd
		}
	}
	return m, cmd
}

func (m model) View() string {
	return "\n"+strings.Join(m.messages, "\n")+"\n" + m.input.View() + "\n\n Press Ctrl+C to quit"
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
