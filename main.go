package main

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
)

type model struct {
	proc      []procses
	highlight int
}

func (m model) Init() tea.Cmd {

	return model{
		proc:      getdata(),
		highlight: 0,
	}
}

func (m model) View() tea.View {
	// s:= ""
	// for index,val := range len(m.proc){
	// 	s+= fmt.Sprintf()
	return tea.NewView(fmt.Sprint(m.highlight, m.proc[0].name, m.proc[0].pid, m.proc[0].ram))
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

}

func main() {
	l := getdata()
	p := tea.NewProgram()
	if _, teaErr := p.Run(); teaErr != nil {
		panic(teaErr)
	}
}
