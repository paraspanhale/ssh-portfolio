package ui

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type TickMsg time.Time
type GithubMsg []Project

type Skill struct {
	Name    string
	Percent float64
}

type Project struct {
	Name string `json:"name"`
	Desc string `json:"description"`
}

type Contact struct {
	Email  string
	GitHub string
}

type Model struct {
	State     int
	Bio       string
	Skills    []Skill
	Projects  []Project
	Contact   Contact
	Quitting  bool
	Width     int
	Height    int
	IntroTick int
}

var (
	accent   = lipgloss.Color("#00FF41")
	cyan     = lipgloss.Color("#00D7FF")
	deepBlue = lipgloss.Color("#5F5FAF")
	white    = lipgloss.Color("#FFFFFF")
	gray     = lipgloss.Color("#383838")
)

func NewModel() Model {
	return Model{
		State: 0,
		Bio:   "Hey there! Welcome to this page myself a fellow learner and sort of developer interested in the tech world. Currently focused on learning as many as programming languages which are actually useful for the future.",
		Skills: []Skill{
			 {Name: "Linux", Percent: 80},{Name: "Python", Percent: 40},
			{Name: "System Design", Percent: 50}, 
		},
		Projects: []Project{
			{Name: "Loading GitHub...", Desc: "Establishing uplink to repositories..."},
		},
		Contact: Contact{
			Email:  "paraspanhalepro@gmail.com",
			GitHub: "https://github.com/paraspanhale",
		},
	}
}

func fetchGithubRepos() tea.Msg {
	url := "https://api.github.com/users/paraspanhale/repos?sort=updated&per_page=10"
	resp, err := http.Get(url)
	if err != nil {
		return GithubMsg{}
	}
	defer resp.Body.Close()

	var repos []Project
	if err := json.NewDecoder(resp.Body).Decode(&repos); err != nil {
		return GithubMsg{}
	}
	return GithubMsg(repos)
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		tea.Tick(time.Millisecond*40, func(t time.Time) tea.Msg { return TickMsg(t) }),
		fetchGithubRepos,
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case GithubMsg:
		m.Projects = msg
		return m, nil
	case TickMsg:
		m.IntroTick++
		if m.State == 0 && m.IntroTick > 35 {
			m.State = 1
		}
		return m, tea.Tick(time.Millisecond*40, func(t time.Time) tea.Msg { return TickMsg(t) })
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c": return m, tea.Quit
		case "h": m.State = 1
		case "s": m.State = 2
		case "p": m.State = 3
		case "c": m.State = 4 // Added 'c' for Contact
		}
	case tea.WindowSizeMsg:
		m.Width, m.Height = msg.Width, msg.Height
	}
	return m, nil
}

func (m Model) View() string {
	switch m.State {
	case 0: return m.introView()
	case 1: return m.homeView()
	case 2: return m.skillsView()
	case 3: return m.projectsView()
	case 4: return m.contactView() // Added contact state
	default: return "Initializing..."
	}
}

// --- RENDERING ENGINES ---

func (m Model) renderVortex(w, h int) string {
	var s strings.Builder
	chars := []rune(" .':*oO8@#")
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			nx := (float64(x)/float64(w) - 0.5) * 2.0
			ny := (float64(y)/float64(h) - 0.5) * 2.0 * 2.0
			dist := math.Sqrt(nx*nx + ny*ny)
			angle := math.Atan2(ny, nx)
			twist := 3.0 * dist
			rot := float64(m.IntroTick) * 0.15
			intensity := math.Sin(angle*2.0 - twist + rot)
			if dist < 0.8 && intensity > 0.3 {
				idx := int((intensity * (1.1 - dist)) * float64(len(chars)-1))
				if idx < 0 { idx = 0 }
				if idx >= len(chars) { idx = len(chars) - 1 }
				style := lipgloss.NewStyle().Foreground(deepBlue)
				if intensity > 0.7 { style = style.Foreground(white).Bold(true) }
				if dist < 0.15 { style = style.Foreground(cyan) }
				s.WriteString(style.Render(string(chars[idx])))
			} else {
				s.WriteString(" ")
			}
		}
		s.WriteRune('\n')
	}
	return s.String()
}

func (m Model) introView() string {
	if m.Width == 0 { return "Connecting..." }
	return "\n\n" + m.renderVortex(m.Width, 22) + "\n" +
		lipgloss.NewStyle().Width(m.Width).Align(lipgloss.Center).Foreground(cyan).Render("ESTABLISHING ENCRYPTED UPLINK...")
}

func (m Model) homeView() string {
	sideStyle := lipgloss.NewStyle().Border(lipgloss.NormalBorder(), false, true, false, false).BorderForeground(gray).Padding(0, 2).Width(38)
	bioHeader := lipgloss.NewStyle().Foreground(accent).Bold(true).Render("About me")
	bioText := lipgloss.NewStyle().Width(34).Render(m.Bio)
	sysInfo := lipgloss.NewStyle().Foreground(gray).Render(fmt.Sprintf("\nOS     : EndeavourOS\nWM     : Hyprland\nUptime : %ds", m.IntroTick/25))
	leftPanel := sideStyle.Render(lipgloss.JoinVertical(lipgloss.Left, bioHeader, "\n", bioText, sysInfo))
	vortex := m.renderVortex(55, 18)
	rightPanel := lipgloss.NewStyle().PaddingLeft(2).Render(vortex)
	return "\n" + lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, rightPanel) + m.footer()
}

func (m Model) skillsView() string {
	var s strings.Builder
	header := lipgloss.NewStyle().Foreground(cyan).Bold(true).Render(" 🖥️  Languages")
	s.WriteString(header + "\n\n")

	for _, sk := range m.Skills {
		// Use the static percent directly instead of the animated displayPercent
		fullBlocks := int(sk.Percent / 5)
		
		bar := lipgloss.NewStyle().Foreground(accent).Render(strings.Repeat("■", fullBlocks))
		track := lipgloss.NewStyle().Foreground(gray).Render(strings.Repeat("□", 20-fullBlocks))
		
		label := lipgloss.NewStyle().Foreground(white).Bold(true).Width(15).Render(sk.Name)
		
		// Use sk.Percent here for a static display
		s.WriteString(fmt.Sprintf("  %s %s%s %3.0f%%\n", label, bar, track, sk.Percent))
	}
	
	s.WriteString("\n" + lipgloss.NewStyle().Foreground(gray).Render(" [ KERNEL_STATUS: OPTIMIZED ]"))
	return "\n" + s.String() + m.footer()
}

func (m Model) projectsView() string {
	var s strings.Builder
	header := lipgloss.NewStyle().Foreground(accent).Bold(true).Render(" 📂 REPOSITORY_INDEX :: [github.com/paraspanhale] ")
	s.WriteString(header + "\n\n")
	for i, p := range m.Projects {
		color := cyan
		if i%2 != 0 { color = lipgloss.Color("#5F5FAF") }
		description := p.Desc
		if description == "" { description = "No description provided." }
		projectBox := lipgloss.NewStyle().Border(lipgloss.NormalBorder(), false, false, false, true).BorderForeground(color).PaddingLeft(2).MarginBottom(1)
		name := lipgloss.NewStyle().Foreground(color).Bold(true).Render(p.Name)
		desc := lipgloss.NewStyle().Foreground(white).Render(description)
		s.WriteString(projectBox.Render(fmt.Sprintf("%s\n%s", name, desc)) + "\n")
	}
	return "\n" + s.String() + m.footer()
}

// --- NEW CONTACT VIEW ---
func (m Model) contactView() string {
	var s strings.Builder
	header := lipgloss.NewStyle().Foreground(accent).Bold(true).Render(" 📡 COMMS_CHANNEL :: [SECURE_CONNECTION] ")
	s.WriteString(header + "\n\n")

	contactInfo := []struct{ Key, Val string }{
		{"EMAIL", m.Contact.Email},
		{"GITHUB", m.Contact.GitHub},
		{"LOC", "Ahmedabad, India"},
		{"OS", "EndeavourOS (ThinkPad T480)"},
	}

	for _, item := range contactInfo {
		key := lipgloss.NewStyle().Foreground(cyan).Width(10).Render(item.Key)
		val := lipgloss.NewStyle().Foreground(white).Render(item.Val)
		s.WriteString(fmt.Sprintf("  %s : %s\n", key, val))
	}



	s.WriteString("\n"  + "\n")
	return "\n" + s.String() + m.footer()
}

func (m Model) footer() string {
	return lipgloss.NewStyle().Border(lipgloss.NormalBorder(), true, false, false, false).BorderForeground(gray).Foreground(gray).PaddingTop(1).Render(" [h] Dashboard  •  [s] Skills  •  [p] Projects  •  [c] Contact  •  [q] Disconnect")
}