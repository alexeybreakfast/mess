package main 

import (
	"fmt"
	"os"
	"strings"
	"sort"
	
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/viewport"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var chm = map[string][]string{
	"alex":			{"vassab", "Kak Dela?"},
	"Dolphin":	{"Олоха", "Я не лоха"},
}

var (
	modalStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
    BorderForeground(lipgloss.Color("#FF6B6B")).
    Background(lipgloss.Color("#1E1E1E")).
    Padding(1, 2).
    Width(50)
	headerStyle = lipgloss.NewStyle().
		Align(lipgloss.Center).
		Bold(true).
		Border(lipgloss.RoundedBorder())
	placeStyle = lipgloss.NewStyle().
		//Background(lipgloss.Color("#ff004d")).
		Border(lipgloss.RoundedBorder())
		//Padding(1, 2)
	//listStyle = lipgloss.NewStyle().
	//	Background(lipgloss.Color("#0400ff"))
	inputStyle = lipgloss.NewStyle().
		//Background(lipgloss.Color("#ff00f7")).
		Border(lipgloss.DoubleBorder())
	listStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder())
)

type chat struct {
	name	string
}

type model struct {
	list				list.Model
	chats				map[string][]string
	cur					string
	listFocused	bool
	
	dop					bool
	dopIn				textinput.Model

	input				textinput.Model
	messages		[]string
	vp					viewport.Model
	bot					bool
	width				int
}

func initialModel() model {
	ti := textinput.New()
	ti.Placeholder = "Vasab maboy..."
	//ti.Focus()

	var names []list.Item
	for n := range chm {
		names = append(names, chat{name: n})
	}

	sort.Slice(names, func(i, j int) bool {
		return names[i].(chat).name < names[j].(chat).name
	})

	lst := list.New(names, list.NewDefaultDelegate(), 0, 0)
	lst.Title = "maboi"
	//lst.Focus()
	
	dopIn := textinput.New()
	dopIn.Placeholder = "Text..."

	vp := viewport.New(0, 0)

	return model{
		list:					lst,
		chats:				chm,
		cur:					"stars",
		listFocused:	true,

		dop:					false,
		dopIn:				dopIn,

		input:				ti,
		messages:			[]string{},
		vp:						vp,
		bot:					true,
	}
}

func (c chat) FilterValue() string {
	return c.name
}

func (c chat) Title() string { return c.name }
func (c chat) Description() string { return "" }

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

func (m *model) sync() {
	var names []list.Item
	for name := range m.chats {
		names = append(names, chat{name: name})
	}

	sort.Slice(names, func(i, j int) bool {
  	return names[i].(chat).name < names[j].(chat).name
  })

  m.list.SetItems(names)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	
	//m.list, cmd = m.list.Update(msg)
	//m.input, cmd = m.input.Update(msg)
	
	var syn bool = false 
	var sh bool = false

	switch msg := msg.(type) {
		case tea.KeyMsg:
			sh = m.listFocused || m.list.FilterState() != list.Unfiltered
			switch msg.Type {
			case tea.KeyCtrlC:
				return m, tea.Quit
			case tea.KeyTab:
				if m.listFocused {
					m.input.Focus()
					m.listFocused = false
				} else {
					m.input.Blur()
					m.listFocused	= true
				}
			case tea.KeyF2:
				if m.listFocused {if m.dop {
						m.dop = false
						m.input.Focus()
					} else {
						m.dop = true
						m.dopIn.Focus()
					}
				}
				return m, nil
			case tea.KeyEnter:
				if m.dop {
					if strings.TrimSpace(m.dopIn.Value()) != "" {
						m.chats[m.dopIn.Value()] = []string{}
						m.dop = false
						//sh = true
						syn = true
					}
					m.dopIn.SetValue("")
				} else {
					if !(m.listFocused) {
						if strings.TrimSpace(m.input.Value()) != "" {
							m.messages = append(m.messages, strings.TrimSpace(m.input.Value()))
						}
						m.input.SetValue("")
						m.vp.SetContent(m.format())
						if m.bot {
							m.vp.GotoBottom()
						}
					} else {
						if m.list.FilterState() == list.Unfiltered {
							if i := m.list.SelectedItem(); i != nil {
								if c, ok := i.(chat); ok {
									m.chats[m.cur]=m.messages
									m.cur = c.name
									m.messages = m.chats[c.name]
									m.vp.SetContent(m.format())
									m.vp.GotoBottom()
									m.input.Focus()
									m.listFocused	= false
								}
							}
						}
					}
				}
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
			sh = true
			verticalSpace := 9
			chatHeight := msg.Height - verticalSpace
			if chatHeight < 1 {
			chatHeight = 1
			}
		
			listWidth := msg.Width / 4

			m.list.SetSize(listWidth, msg.Height-2)

			chatWidth := (msg.Width * 3 / 4)-2
			m.width = chatWidth
			m.input.Width = chatWidth-4
			m.vp.Width = chatWidth-1
			m.vp.Height = chatHeight

			m.vp.SetContent(m.format())

			if m.bot {
				m.vp.GotoBottom()
			}
	}
	
	if sh || syn {
		m.list, cmd = m.list.Update(msg)
		//m.sync()
	}
	
	if syn {
		m.sync()
	}

	if m.dop {
		m.dopIn, _ = m.dopIn.Update(msg)
	} else {
		m.input, _ = m.input.Update(msg)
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
	if m.dop {
		return modalStyle.Render(m.dopIn.View())
	} else {
		return lipgloss.JoinHorizontal(lipgloss.Top, 
			listStyle.Render(m.list.View()),
			lipgloss.JoinVertical(lipgloss.Top,
			headerStyle.Width(m.width-1).Render(m.cur),
			placeStyle.Render(m.vp.View()), 
			inputStyle.Render(m.input.View()), 
			"Press Ctrl+C to quit"))
	}
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
