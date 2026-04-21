package main

import (
	"fmt" // format
	"os"
	"time"
	// unused imports with leading underscore to allow them
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/timer"
	tea "github.com/charmbracelet/bubbletea" // set this alias to match internal name
	"github.com/charmbracelet/lipgloss"
)

// no classes, only structs in go
type model struct {
	timer    timer.Model
	progress progress.Model
	duration time.Duration
	preset   string
	quitting bool
}

func initialModel(preset string) model {
	// Basically says: create 'var' named 'duration' of type 'time-Duration' -> no value = zero value default
	var duration time.Duration

	// preset times to be called via argument
	switch preset {
	case "work":
		duration = 50 * time.Minute
	case "break":
		duration = 10 * time.Minute
	case "test": // test time
		duration = 20 * time.Second
	default:
		duration = 25 * time.Minute // standard pomodoro time
		preset = "Standard (25m)"
	}

	return model{
		timer:    timer.NewWithInterval(duration, time.Second),
		progress: progress.New(progress.WithDefaultGradient()),
		duration: duration,
		preset:   preset,
	}
}

// m model -> binds this function to the struct
func (m model) Init() tea.Cmd {
	return m.timer.Init()
}

// := only if new variables get declared! Auto selects type from right sidea plus creates var
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	// read user keyboard input > q or Ctrl+C to quit
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		}

	case timer.TickMsg:
		var cmd tea.Cmd
		m.timer, cmd = m.timer.Update(msg)
		return m, cmd

	case timer.TimeoutMsg:
		m.quitting = true
		return m, tea.Quit
	}

	return m, nil
}

func (m model) View() string {
	if m.quitting {
		return lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Render("\n  Timer finished! Good focus.\n\n")
	}

	// calc progress
	percent := 1.0 - (m.timer.Timeout.Seconds() / m.duration.Seconds())

	// lipgloss styleing
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("62"))

	s := fmt.Sprintf("\n  %s\n\n  %s\n\n  %s\n\n  (q to quit)\n",
		titleStyle.Render("Pomodoro: "+m.preset),
		m.timer.View(),
		m.progress.ViewAs(percent),
	)

	return s
}

func main() {
	// read arg (e.g. "work" or "break")
	preset := "standard"
	// os.Arg[0] is the name of the program, so second index is the first arg
	if len(os.Args) > 1 {
		preset = os.Args[1]
	}

	m := initialModel(preset)
	p := tea.NewProgram(m)

	if _, err := p.Run(); err != nil {
		fmt.Println("Couldn't start timer because", err)
		os.Exit(1)
	}
}
