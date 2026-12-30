package bubbleteavendored

import (
	"bytes"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

func TestCounterHeadless(t *testing.T) {
	var out bytes.Buffer
	p := tea.NewProgram(Counter{}, tea.WithInput(nil), tea.WithOutput(&out), tea.WithoutRenderer())
	go func() {
		for i := 0; i < 3; i++ {
			p.Send(IncMsg{})
		}
		p.Send(QuitMsg{})
	}()
	done := make(chan struct{})
	var final tea.Model
	var err error
	go func() { final, err = p.Run(); close(done) }()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		p.Kill()
		t.Fatal("program did not quit")
	}
	if err != nil {
		t.Fatal(err)
	}
	if got := final.(Counter).N; got != 3 {
		t.Fatalf("count = %d, want 3", got)
	}
}
