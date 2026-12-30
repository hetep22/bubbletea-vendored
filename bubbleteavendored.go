// Package bubbleteavendored pins charm.land/bubbletea/v2 (formerly
// github.com/charmbracelet/bubbletea) and vendors it, along with all of its
// dependencies, into ./vendor so it can be built offline.
package bubbleteavendored

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
)

// IncMsg increments a Counter; QuitMsg stops the program.
type (
	IncMsg  struct{}
	QuitMsg struct{}
)

// Counter is a minimal tea.Model, useful as a smoke test and starting point.
type Counter struct{ N int }

func (c Counter) Init() tea.Cmd { return nil }

func (c Counter) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case IncMsg:
		c.N++
	case QuitMsg:
		return c, tea.Quit
	}
	return c, nil
}

func (c Counter) View() tea.View { return tea.NewView(fmt.Sprintf("count: %d\n", c.N)) }
