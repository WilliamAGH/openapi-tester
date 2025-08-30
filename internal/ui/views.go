package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Styles for the TUI
var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#4A90E2")).
			Padding(0, 1)

	borderStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#4A90E2")).
			Padding(0, 1)

	statusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00FF00")).
			Bold(true)

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF0000")).
			Bold(true)

	infoStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#0000FF"))

	progressStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFF00"))

	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#888888")).
			Padding(0, 1)
)

// renderHeader renders the application header
func (m Model) renderHeader() string {
	title := titleStyle.Render("OpenAPI Tester v1.0")
	url := fmt.Sprintf("URL: %s", m.openapiURL)

	return lipgloss.JoinVertical(lipgloss.Left, title, url)
}

// renderStatus renders the current status
func (m Model) renderStatus() string {
	status := "🔄 Initializing..."
	return fmt.Sprintf("Status: %s", statusStyle.Render(status))
}

// renderDomains renders the domains section
func (m Model) renderDomains() string {
	header := "┌─ Domains ─"
	content := "│ No domains loaded yet"
	footer := "└─────────────────────────────────────"

	return strings.Join([]string{header, content, footer}, "\n")
}

// renderCurrentTest renders the current test section
func (m Model) renderCurrentTest() string {
	header := "┌─ Current Test ─"
	content := "│ No test running"
	footer := "└─────────────────────────────────────"

	return strings.Join([]string{header, content, footer}, "\n")
}

// renderControls renders the controls section
func (m Model) renderControls() string {
	header := "┌─ Controls ─"
	content := "│ [Start] [Pause] [Stop] [Config] [Help] [Quit]"
	footer := "└─────────────────────────────────────"

	return strings.Join([]string{header, content, footer}, "\n")
}
