package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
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

// looks for presets file and provides default presets
func loadPresets() map[string]string {
	// default loadPresets
	presets := map[string]string{
		"work":  "50m",
		"break": "10m",
	}

	configPath := filepath.Base("~/.config/yapt/presets.json")

	// read json
	data, err := os.ReadFile(configPath)
	if err != nil {
		return presets // no file -> default presets
	}

	// override map with json content
	err = json.Unmarshal(data, &presets)
	if err != nil {
		fmt.Println("WARNING: presets.json faulty; using default presets")
	}

	return presets
}

// initialModel with map
func initialModel(input string, customName string, presets map[string]string) model {
	var duration time.Duration
	presetName := customName

	// input correct time format?
	parsedTime, err := time.ParseDuration(input)

	if err == nil {
		// yes
		duration = parsedTime
		if presetName == "" {
			presetName = fmt.Sprintf("Custom (%s)", input)
		}
	} else {
		// no -> input in presets json?
		presetDurationStr, exists := presets[input]
		if exists {
			duration, _ = time.ParseDuration(presetDurationStr)
		} else {
			// fallback
			duration = 25 * time.Minute
			if presetName == "" {
				presetName = "Standard (25m)"
			}
		}
	}

	return model{
		timer:    timer.NewWithInterval(duration, time.Second),
		progress: progress.New(progress.WithDefaultGradient()),
		duration: duration,
		preset:   presetName,
	}
}

// m model -> binds this function to the struct
func (m model) Init() tea.Cmd {
	return m.timer.Init()
}

// := only if new variables get declared! Auto selects type from right sidea plus creates var
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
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

	return fmt.Sprintf("\n  %s\n\n  %s\n\n  %s\n\n  (q to quit)\n",
		titleStyle.Render("Pomodoro: "+m.preset),
		m.timer.View(),
		m.progress.ViewAs(percent),
	)
}

func main() {
	nameFlag := flag.String("n", "", "custom name for temp timer")
	flag.Parse()
	args := flag.Args()

	input := "standard"
	// os.Arg[0] is the name of the program, so second index is the first arg
	if len(args) > 0 {
		input = args[0]
	}

	// load json
	presets := loadPresets()

	// now takes map
	m := initialModel(input, *nameFlag, presets)
	p := tea.NewProgram(m)

	if _, err := p.Run(); err != nil {
		fmt.Println("Couldn't start timer: ", err)
		os.Exit(1)
	}
}
