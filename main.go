package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	tea "charm.land/bubbletea/v2"
)

type choice struct {
	title    string
	selected bool
}

type model struct {
	items  []choice
	cursor int
}

func initialModel() model {
	cmd := exec.Command("zsh", "-c", "echo Hello From Zsh")
	output, _ := cmd.CombinedOutput()
	outputString := strings.ReplaceAll(string(output), "\n", "")

	return model{
		items:  []choice{{title: outputString, selected: true}, {title: "b", selected: false}, {title: "c", selected: false}},
		cursor: 0,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.items)-1 {
				m.cursor++
			}
		case "space", "enter":
			m.items[m.cursor].selected = !m.items[m.cursor].selected
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	var builder strings.Builder
	builder.WriteString("Shopping list\n\n")

	for i, item := range m.items {
		cursor := " "
		checkbox := " "

		if i == m.cursor {
			cursor = ">"
		}
		if item.selected {
			checkbox = "X"
		}

		builder.WriteString(createItemString(cursor, checkbox, item.title))
	}

	return tea.NewView(builder.String())
}

func createItemString(cursor string, checkbox string, title string) string {
	return cursor + " [" + checkbox + "]: " + title + "\n"
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
