package main

import (
	"fmt"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var baseStyle = lipgloss.NewStyle().
	Border(lipgloss.NormalBorder()).
	BorderForeground(lipgloss.Color("#641882"))

type appState int

const (
	stateClass appState = iota
	stateProblem
	stateInstruction
	stateResult
)

type model struct {
	state              appState
	table              table.Model
	classeSelecionada  string
	problemSelecionado string
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			switch m.state {
			case stateClass:
				return m, tea.Quit

			case stateProblem:
				m.state = stateClass
				m.table = tableClass()

			case stateInstruction:
				m.state = stateProblem
				m.table = tableProblem(m.classeSelecionada)

			case stateResult:
				m.state = stateProblem
				m.table = tableProblem(m.classeSelecionada)
			}
		case "q", "ctrl+c":
			return m, tea.Quit
		case "enter":
			switch m.state {
			case stateClass:
				m.classeSelecionada = m.table.SelectedRow()[0]
				m.state = stateProblem
				m.table = tableProblem(m.classeSelecionada)
				return m, nil

			case stateProblem:
				m.problemSelecionado = m.table.SelectedRow()[0]
				m.state = stateInstruction
				return m, nil

			case stateInstruction:
				m.state = stateResult
				m.table = tableResult(m.problemSelecionado)
				return m, nil
			}
		case "space":
			if m.table.Focused() {
				m.table.Blur()
			} else {
				m.table.Focus()
			}
		}
	}
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {
	footer := "v0.1.0\n " + m.table.HelpView() + "\n "

	switch m.state {
	case stateInstruction:
		content := baseStyle.Render(instructionScreen(m.problemSelecionado)) + footer
		return tea.NewView(content)
	default:
		content := baseStyle.Render(m.table.View()) + footer
		return tea.NewView(content)
	}
}
func tableClass() table.Model {
	columns := []table.Column{
		{Title: "VortexDrive", Width: 50},
	}
	rows := []table.Row{
		{"🌐 Internet"},
		{"🐢 Lentidão"},
		{"🖨️ Impressora"},
	}
	menuC := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(10),
		table.WithWidth(50),
	)
	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("#641882")).
		Foreground(lipgloss.Color("#641882")).
		BorderBottom(true).
		Bold(false)
	s.Cell = s.Cell.
		Foreground(lipgloss.Color("#ab0fe9"))
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("#418222")).
		Background(lipgloss.Color("#222321")).
		BorderBottom(true).
		Bold(false)
	menuC.SetStyles(s)

	return menuC
}
func tableProblem(classeSelecionada string) table.Model {
	titulo := fmt.Sprintf("VortexDrive: %s", classeSelecionada)
	columns := []table.Column{
		{Title: titulo, Width: 50},
	}
	var rows []table.Row
	for _, problem := range catalogProblem[classeSelecionada] {
		rows = append(rows, table.Row{problem.Options})
	}
	menuP := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(5),
		table.WithWidth(50),
	)
	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("#641882")).
		Foreground(lipgloss.Color("#ab0fe9")).
		BorderBottom(true).
		Bold(false)
	s.Cell = s.Cell.
		Foreground(lipgloss.Color("#ab0fe9"))
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("#418822")).
		Background(lipgloss.Color("#222321")).
		BorderBottom(true).
		Bold(false)
	menuP.SetStyles(s)

	return menuP

}
func main() {
	m := model{table: tableClass()}
	if _, err := tea.NewProgram(m).Run(); err != nil {
		fmt.Println("Erro ao iniciar o programa", err)
	}
}
func instructionScreen(problemSelecionado string) string {

	styleButton := lipgloss.NewStyle().
		Padding(0, 1).
		Background(lipgloss.Color("#222321")).
		Foreground(lipgloss.Color("#ab0fe9"))

	styleBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#663145")).
		Width(48).
		Padding(1, 2)

	instruction := catalogInstruction[problemSelecionado]
	buttons := lipgloss.JoinHorizontal(
		lipgloss.Center,
		"     ",
		styleButton.Render("[Sim](enter)"),
		"     ",
		styleButton.Render("[Não](esc)"),
	)
	body := lipgloss.JoinVertical(
		lipgloss.Center,
		instruction,
		" ",
		buttons,
	)

	return styleBox.Render(body)

}
func tableResult(problemaSelecionado string) table.Model {
	titulo := fmt.Sprintf("VortexDrive: %s", problemaSelecionado)
	columns := []table.Column{
		{Title: titulo, Width: 50},
	}
	rows := []table.Row{
		{"isso é só um teste"},
	}
	menuR := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(10),
		table.WithWidth(50),
	)
	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("#641882")).
		Foreground(lipgloss.Color("#641882")).
		BorderBottom(true).
		Bold(false)
	s.Cell = s.Cell.
		Foreground(lipgloss.Color("#ab0fe9"))
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("#418222")).
		Background(lipgloss.Color("#222321")).
		BorderBottom(true).
		Bold(false)
	menuR.SetStyles(s)

	return menuR
}
