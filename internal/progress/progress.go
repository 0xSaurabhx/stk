package progress

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			Padding(0, 1)

	statusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#A0A0A0")).
			Italic(true)

	progressStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7D56F4"))
)

// Phase represents what the progress UI is currently showing.
type Phase int

const (
	PhaseIdle Phase = iota
	PhaseDownloading
	PhaseVerifying
	PhaseExtracting
	PhaseConverting
)

// --- Bubbletea messages ---

type tickMsg time.Time
type downloadProgressMsg struct {
	bytesRead int64
	total     int64
}
type phaseDoneMsg struct {
	err error
}
type spinnerTickMsg struct{}

// Model is the bubbletea model for progress display.
type Model struct {
	spinner    spinner.Model
	progress   progress.Model
	phase      Phase
	phaseName  string
	message    string
	bytesRead  int64
	totalBytes int64
	width      int
	err        error
	done       bool
	nonTTY     bool
}

// NewModel creates a new progress model.
func NewModel(phaseName string) Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	p := progress.New(
		progress.WithDefaultGradient(),
		progress.WithWidth(40),
	)

	return Model{
		spinner:   s,
		progress:  p,
		phase:     PhaseIdle,
		phaseName: phaseName,
		width:     80,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, tickCmd())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "q" || msg.String() == "esc" {
			return m, tea.Quit
		}
		return m, nil

	case tea.WindowSizeMsg:
		m.width = msg.Width
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case tickMsg:
		return m, tickCmd()

	case downloadProgressMsg:
		m.bytesRead = msg.bytesRead
		m.totalBytes = msg.total
		m.phase = PhaseDownloading
		return m, nil

	case phaseDoneMsg:
		m.err = msg.err
		m.done = true
		return m, tea.Quit

	default:
		return m, nil
	}
}

func (m Model) View() string {
	if m.done && m.err != nil {
		return fmt.Sprintf("\n  ✗ Error: %v\n", m.err)
	}
	if m.done {
		return ""
	}

	var sb strings.Builder

	// Phase title
	sb.WriteString(titleStyle.Render(m.phaseName))
	sb.WriteString("\n\n")

	// Status message
	if m.message != "" {
		sb.WriteString(statusStyle.Render(m.message))
		sb.WriteString("\n\n")
	}

	switch m.phase {
	case PhaseDownloading:
		if m.totalBytes > 0 {
			pct := float64(m.bytesRead) / float64(m.totalBytes)
			sb.WriteString(m.progress.ViewAs(pct))
			sb.WriteString("\n")
			sb.WriteString(fmt.Sprintf("  %s / %s",
				formatBytes(m.bytesRead),
				formatBytes(m.totalBytes),
			))
		} else {
			sb.WriteString(m.spinner.View())
			sb.WriteString(" Downloading...")
		}
	case PhaseVerifying:
		sb.WriteString(m.spinner.View())
		sb.WriteString(" Verifying checksum...")
	case PhaseExtracting:
		sb.WriteString(m.spinner.View())
		sb.WriteString(" Extracting...")
	case PhaseConverting:
		sb.WriteString(m.spinner.View())
		sb.WriteString(" Converting...")
	default:
		sb.WriteString(m.spinner.View())
		sb.WriteString(" Working...")
	}

	sb.WriteString("\n")

	return sb.String()
}

// SetPhase updates the current phase.
func (m *Model) SetPhase(phase Phase, message string) {
	m.phase = phase
	m.message = message
}

// UpdateProgress updates the download progress.
func (m *Model) UpdateProgress(bytesRead, total int64) {
	m.bytesRead = bytesRead
	m.totalBytes = total
	m.phase = PhaseDownloading
}

// --- Non-TTY Progress Reporter ---

// Reporter provides simple progress output for non-TTY environments.
type Reporter struct {
	phaseName string
	lastPct   int
	w         io.Writer
}

// NewReporter creates a non-TTY progress reporter.
func NewReporter(phaseName string) *Reporter {
	w := os.Stderr
	if w == nil {
		w = os.Stdout
	}
	return &Reporter{phaseName: phaseName, w: w}
}

// SetPhase updates the current phase.
func (r *Reporter) SetPhase(phase string, message string) {
	r.phaseName = phase
	r.lastPct = 0
	fmt.Fprintf(r.w, "\n[%s] %s\n", phase, message)
}

// UpdateProgress reports download progress.
func (r *Reporter) UpdateProgress(bytesRead, total int64) {
	if total <= 0 {
		return
	}
	pct := int(float64(bytesRead) / float64(total) * 100)
	if pct >= r.lastPct+10 || pct == 100 {
		fmt.Fprintf(r.w, "\r  %s %d%% (%s / %s)",
			"⬇",
			pct,
			formatBytes(bytesRead),
			formatBytes(total),
		)
		r.lastPct = pct
	}
}

// Done signals completion.
func (r *Reporter) Done(err error) {
	if err != nil {
		fmt.Fprintf(r.w, "\n[error] %v\n", err)
	} else {
		fmt.Fprintf(r.w, "\n[done] %s completed.\n", r.phaseName)
	}
}

// --- TUI Runner ---

// RunTUI starts the bubbletea program for progress display.
func RunTUI(model Model) error {
	p := tea.NewProgram(model, tea.WithAltScreen())
	_, err := p.Run()
	return err
}

// --- Helpers ---

func tickCmd() tea.Cmd {
	return tea.Tick(time.Millisecond*100, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(b)/float64(div), "KMGTPE"[exp])
}

// IsTTY checks if stderr is a terminal.
func IsTTY() bool {
	fi, err := os.Stderr.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}
