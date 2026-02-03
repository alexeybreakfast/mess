package main 

import (
	"fmt"
	"os"
	"strings"
	
	"github.com/charmbracelet/bubbles/viewport"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	placeStyle = lipgloss.NewStyle().
		//Background(lipgloss.Color("#ff004d")).
		Border(lipgloss.RoundedBorder())
		//Padding(1, 2)
	//listStyle = lipgloss.NewStyle().
	//	Background(lipgloss.Color("#0400ff"))
	inputStyle = lipgloss.NewStyle().
		//Background(lipgloss.Color("#ff00f7")).
		Border(lipgloss.DoubleBorder())
)

type model struct {
	input			textinput.Model
	messages	[]string
	vp				viewport.Model
	bot				bool
}

func initialModel() model {
	ti := textinput.New()
	ti.Placeholder = "Vasab maboy..."
	ti.Focus()
	
	vp := viewport.New(0, 0)

	return model{
		input:		ti,
		messages:	[]string{},
		vp:				vp,
		bot:			true,
	}
}

func (m model) isAtBottom() bool {
	if m.vp.Height <= 0 || len(m.messages) == 0 {
		return true
	}
	maxOffset := len(m.messages) - m.vp.Height
	if maxOffset < 0 {
		maxOffset = 0
	}

	return m.vp.YOffset >= maxOffset
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	
	switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.Type {
			case tea.KeyCtrlC, tea.KeyEsc:
				//fmt.Println("Lol")
				return m, tea.Quit
			case tea.KeyEnter:
				//mos := m.input.Value()
				if strings.TrimSpace(m.input.Value()) != "" {
					m.messages = append(m.messages, strings.TrimSpace(m.input.Value()))
				}
				m.input.SetValue("")
				m.vp.SetContent(m.format())
				if m.bot {
					m.vp.GotoBottom()
				}
				//return m, cmd
			case tea.KeyUp:
				m.vp.LineUp(2)
				m.bot = m.isAtBottom()

			case tea.KeyDown:
				m.vp.LineDown(2)
				m.bot = m.isAtBottom()
			case tea.KeyCtrlUp:
				m.vp.PageUp()
				m.bot = m.isAtBottom()
			case tea.KeyCtrlDown:
				m.vp.PageDown()
				m.bot = m.isAtBottom()
			}
		case tea.WindowSizeMsg:
			verticalSpace := 6
			chatHeight := msg.Height - verticalSpace
			if chatHeight < 1 {
			chatHeight = 1
			}
		

			chatWidth := msg.Width
			m.input.Width = chatWidth-5
			m.vp.Width = chatWidth-2
			m.vp.Height = chatHeight

			m.vp.SetContent(m.format())

			if m.bot {
				m.vp.GotoBottom()
			}
	}
	return m, cmd
}

func (m model) format() string {
	if len(m.messages) == 0 {
		return "Nope"
	}
	return strings.Join(m.messages, "\n")
}

func (m model) View() string {
	//return "\n"+ placeStyle.Render(m.vp.View()) + "\n" + inputStyle.Render(m.input.View()) + "\n\n Press Ctrl+C to quit"
	return lipgloss.JoinVertical(lipgloss.Top, placeStyle.Render(m.vp.View()), inputStyle.Render(m.input.View()), "Press Ctrl+C/Esc to quit")
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
