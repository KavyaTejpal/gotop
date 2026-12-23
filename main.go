package main

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
)

type model struct {
	proc      []procses
	highlight int
}

func initialModel() model {
	return model{
		proc:      getdata(),
		highlight: 0,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) View() tea.View {
	s := ""
	for i := 0; i < 10; i++ {
		c := " "
		if i == m.highlight {
			c = ">"
		}

		s += fmt.Sprintf("[%s] %d %s %d \n", c, m.proc[i].pid, m.proc[i].name, m.proc[i].ram)
	}
	return tea.NewView(s)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit

		case "up", "k":
			if m.highlight > 0 {
				m.highlight--
			}

		case "down", "j":
			if m.highlight < 9 {
				m.highlight++
			}
		}
	}

	return m, nil
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, teaErr := p.Run(); teaErr != nil {
		panic(teaErr)
	}
}
