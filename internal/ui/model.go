package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"openapi-tester/internal/core"
)

// Screen represents different TUI screens
type Screen int

const (
	ScreenMainMenu Screen = iota
	ScreenURLInput
	ScreenSettings
	ScreenHelp
	ScreenTesting
)

// TUIModel represents the TUI application state
type TUIModel struct {
	args          interface{} // Will be *Arguments from main
	config        *core.Config
	currentScreen Screen
	selectedIndex int
	urlInput      string
	loading       bool
	errorMsg      string
	tester        *core.Tester
	width         int
	height        int
}

// Model represents the main application state
type Model struct {
	openapiURL string
	config     *core.Config
	tester     *core.Tester
	width      int
	height     int
	quitting   bool
	loading    bool
	errorMsg   string
}

// NewModel creates a new application model for direct testing
func NewModel(openapiURL string) Model {
	config := core.NewConfig()
	config.OpenAPI.URL = openapiURL

	tester := core.NewTester()
	tester.SetConfig(config)

	return Model{
		openapiURL: openapiURL,
		config:     config,
		tester:     tester,
	}
}

// NewTUIModel creates a new TUI model for interactive mode
func NewTUIModel(args interface{}) TUIModel {
	config := core.NewConfig()

	return TUIModel{
		args:          args,
		config:        config,
		currentScreen: ScreenMainMenu,
		selectedIndex: 0,
		urlInput:      "http://localhost:8080/v3/api-docs",
	}
}

// Init initializes the TUI application
func (m TUIModel) Init() tea.Cmd {
	return nil
}

// Update handles messages and updates the TUI model
func (m TUIModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m.UpdateTUI(msg)
}

// View renders the current TUI state
func (m TUIModel) View() string {
	return m.ViewTUI()
}

// UpdateTUI handles messages and updates the TUI model
func (m TUIModel) UpdateTUI(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "enter":
			return m.handleEnter()
		case "up", "k":
			if m.selectedIndex > 0 {
				m.selectedIndex--
			}
		case "down", "j":
			maxIndex := m.getMaxIndex()
			if m.selectedIndex < maxIndex {
				m.selectedIndex++
			}
		case "backspace":
			if m.currentScreen == ScreenURLInput && len(m.urlInput) > 0 {
				m.urlInput = m.urlInput[:len(m.urlInput)-1]
			}
		default:
			if m.currentScreen == ScreenURLInput {
				m.urlInput += msg.String()
			}
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}

	return m, nil
}

// ViewTUI renders the current TUI state
func (m TUIModel) ViewTUI() string {
	switch m.currentScreen {
	case ScreenMainMenu:
		return m.renderMainMenu()
	case ScreenURLInput:
		return m.renderURLInput()
	case ScreenSettings:
		return m.renderSettings()
	case ScreenHelp:
		return m.renderHelp()
	case ScreenTesting:
		return m.renderTesting()
	default:
		return m.renderMainMenu()
	}
}

// handleEnter handles the Enter key press based on current screen
func (m TUIModel) handleEnter() (tea.Model, tea.Cmd) {
	switch m.currentScreen {
	case ScreenMainMenu:
		switch m.selectedIndex {
		case 0: // Quick Start
			m.currentScreen = ScreenTesting
			return m, m.startQuickTest()
		case 1: // Custom URL
			m.currentScreen = ScreenURLInput
			m.selectedIndex = 0
		case 2: // Load Config
			// TODO: Implement config loading
		case 3: // Recent Tests
			// TODO: Implement recent tests
		case 4: // Settings
			m.currentScreen = ScreenSettings
			m.selectedIndex = 0
		case 5: // Help
			m.currentScreen = ScreenHelp
		}
	case ScreenURLInput:
		switch m.selectedIndex {
		case 0: // Validate URL
			return m, m.validateURL()
		case 1: // Start Test
			m.currentScreen = ScreenTesting
			return m, m.startCustomTest()
		case 2: // Back
			m.currentScreen = ScreenMainMenu
			m.selectedIndex = 0
		}
	case ScreenSettings:
		if m.selectedIndex == 0 { // Back
			m.currentScreen = ScreenMainMenu
			m.selectedIndex = 0
		}
	case ScreenHelp:
		m.currentScreen = ScreenMainMenu
		m.selectedIndex = 0
	}

	return m, nil
}

// getMaxIndex returns the maximum selectable index for current screen
func (m TUIModel) getMaxIndex() int {
	switch m.currentScreen {
	case ScreenMainMenu:
		return 5 // 6 options (0-5)
	case ScreenURLInput:
		return 2 // 3 options (0-2)
	case ScreenSettings:
		return 0 // 1 option (0)
	case ScreenHelp:
		return 0 // 1 option (0)
	default:
		return 0
	}
}

// startQuickTest starts testing with default URL
func (m TUIModel) startQuickTest() tea.Cmd {
	return func() tea.Msg {
		// TODO: Implement quick test
		return nil
	}
}

// startCustomTest starts testing with custom URL
func (m TUIModel) startCustomTest() tea.Cmd {
	return func() tea.Msg {
		// TODO: Implement custom test
		return nil
	}
}

// validateURL validates the entered URL
func (m TUIModel) validateURL() tea.Cmd {
	return func() tea.Msg {
		// TODO: Implement URL validation
		return nil
	}
}

// renderMainMenu renders the main menu screen
func (m TUIModel) renderMainMenu() string {
	menuItems := []string{
		"🚀 Quick Start",
		"🔗 Custom URL",
		"📁 Load Config",
		"🕒 Recent Tests",
		"⚙️  Settings",
		"❓ Help",
	}

	var content strings.Builder
	content.WriteString("┌─ OpenAPI Tester v1.0 ─")
	content.WriteString(strings.Repeat("─", 50))
	content.WriteString("┐\n")

	for i, item := range menuItems {
		if i == m.selectedIndex {
			content.WriteString("│ > ")
			content.WriteString(item)
		} else {
			content.WriteString("│   ")
			content.WriteString(item)
		}
		content.WriteString(strings.Repeat(" ", 50-len(item)-4))
		content.WriteString("│\n")
	}

	content.WriteString("└")
	content.WriteString(strings.Repeat("─", 70))
	content.WriteString("┘\n")

	content.WriteString("\nUse ↑↓ to navigate, Enter to select, Ctrl+C to quit")

	return content.String()
}

// renderURLInput renders the URL input screen
func (m TUIModel) renderURLInput() string {
	var content strings.Builder
	content.WriteString("┌─ Enter OpenAPI URL ─")
	content.WriteString(strings.Repeat("─", 40))
	content.WriteString("┐\n")
	content.WriteString("│                                                                │\n")
	content.WriteString("│ OpenAPI Specification URL:                                    │\n")
	content.WriteString("│ ┌")
	content.WriteString(strings.Repeat("─", 60))
	content.WriteString("┐ │\n")
	content.WriteString("│ │ ")
	content.WriteString(m.urlInput)
	content.WriteString(strings.Repeat(" ", 58-len(m.urlInput)))
	content.WriteString("│ │\n")
	content.WriteString("│ └")
	content.WriteString(strings.Repeat("─", 60))
	content.WriteString("┘ │\n")
	content.WriteString("│                                                                │\n")

	buttons := []string{"[Validate URL]", "[Start Test]", "[Back]"}
	for i, button := range buttons {
		if i == m.selectedIndex {
			content.WriteString("│ > ")
			content.WriteString(button)
		} else {
			content.WriteString("│   ")
			content.WriteString(button)
		}
		content.WriteString(strings.Repeat(" ", 15-len(button)))
	}
	content.WriteString("│\n")

	content.WriteString("└")
	content.WriteString(strings.Repeat("─", 70))
	content.WriteString("┘\n")

	return content.String()
}

// renderSettings renders the settings screen
func (m TUIModel) renderSettings() string {
	var content strings.Builder
	content.WriteString("┌─ Settings ─")
	content.WriteString(strings.Repeat("─", 55))
	content.WriteString("┐\n")
	content.WriteString("│                                                                │\n")
	content.WriteString("│ Configuration options will be implemented here...            │\n")
	content.WriteString("│                                                                │\n")
	content.WriteString("│ [Back]                                                         │\n")
	content.WriteString("└")
	content.WriteString(strings.Repeat("─", 70))
	content.WriteString("┘\n")

	return content.String()
}

// renderHelp renders the help screen
func (m TUIModel) renderHelp() string {
	var content strings.Builder
	content.WriteString("┌─ Help ─")
	content.WriteString(strings.Repeat("─", 60))
	content.WriteString("┐\n")
	content.WriteString("│                                                                │\n")
	content.WriteString("│ OpenAPI Tester is a tool for testing API endpoints defined   │\n")
	content.WriteString("│ in OpenAPI specifications.                                    │\n")
	content.WriteString("│                                                                │\n")
	content.WriteString("│ Usage:                                                        │\n")
	content.WriteString("│   openapi-tester [URL]       # Test specific API              │\n")
	content.WriteString("│   openapi-tester             # Interactive TUI mode           │\n")
	content.WriteString("│                                                                │\n")
	content.WriteString("│ Options:                                                       │\n")
	content.WriteString("│   --config FILE           Configuration file                  │\n")
	content.WriteString("│   --auth-token TOKEN      Bearer token                        │\n")
	content.WriteString("│   --concurrency NUM       Concurrent requests                 │\n")
	content.WriteString("│   --help                  Show help                           │\n")
	content.WriteString("│                                                                │\n")
	content.WriteString("│ [OK]                                                            │\n")
	content.WriteString("└")
	content.WriteString(strings.Repeat("─", 70))
	content.WriteString("┘\n")

	return content.String()
}

// renderTesting renders the testing screen
func (m TUIModel) renderTesting() string {
	var content strings.Builder
	content.WriteString("┌─ Testing ─")
	content.WriteString(strings.Repeat("─", 57))
	content.WriteString("┐\n")
	content.WriteString("│                                                                │\n")
	content.WriteString("│ Testing in progress...                                        │\n")
	content.WriteString("│                                                                │\n")
	content.WriteString("│ Press 'q' to stop testing                                     │\n")
	content.WriteString("└")
	content.WriteString(strings.Repeat("─", 70))
	content.WriteString("┘\n")

	return content.String()
}

// Init initializes the application
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles messages and updates the model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		case "s":
			// Start testing
			if !m.tester.IsRunning() && !m.loading {
				m.loading = true
				m.errorMsg = ""
				return m, m.loadAndStartTesting()
			}
		case "p":
			// Pause/Stop testing
			if m.tester.IsRunning() {
				m.tester.StopTesting()
			}
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case loadSpecMsg:
		m.loading = false
		if msg.err != nil {
			m.errorMsg = msg.err.Error()
		} else {
			// Start testing
			go m.tester.StartTesting()
		}
	}

	return m, nil
}

// loadAndStartTesting loads the OpenAPI spec and starts testing
func (m Model) loadAndStartTesting() tea.Cmd {
	return func() tea.Msg {
		err := m.tester.LoadOpenAPISpec(m.openapiURL)
		return loadSpecMsg{err: err}
	}
}

// loadSpecMsg represents a message for when spec loading is complete
type loadSpecMsg struct {
	err error
}

// View renders the current state of the application
func (m Model) View() string {
	if m.quitting {
		return "Goodbye!\n"
	}

	return m.renderMainView()
}

// renderMainView renders the main application interface
func (m Model) renderMainView() string {
	var status string
	if m.errorMsg != "" {
		status = "❌ Error: " + m.errorMsg
	} else if m.loading {
		status = "🔄 Fetching OpenAPI spec..."
	} else if m.tester.IsRunning() {
		status = "🟢 Testing in progress..."
	} else {
		status = "⏸️ Ready to start testing"
	}

	content := "OpenAPI Tester v1.0\n" +
		"URL: " + m.openapiURL + "\n" +
		"Status: " + status + "\n\n"

	if !m.loading && m.errorMsg == "" {
		content += "Controls:\n" +
			"  [s] Start testing\n" +
			"  [p] Pause/Stop testing\n" +
			"  [q] Quit\n"
	}

	return content
}
