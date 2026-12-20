package main

import (
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
)

func main() {
	_ = textinput.New()
	_ = lipgloss.NewStyle()
	fmt.Println("Butler is ready!", tea.NewProgram(nil))
}
