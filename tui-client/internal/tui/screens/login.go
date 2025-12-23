package screens

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type LoginModel struct {
	usernameInput textinput.Model
	passwordInput textinput.Model
	focusIndex    int
	err           error
	loading       bool
}

func NewLoginModel() LoginModel {
	usernameInput := textinput.New()
	usernameInput.Placeholder = "email or username"
	usernameInput.Focus()
	usernameInput.CharLimit = 100
	usernameInput.Width = 40

	passwordInput := textinput.New()
	passwordInput.Placeholder = "password"
	passwordInput.EchoMode = textinput.EchoPassword
	passwordInput.EchoCharacter = '*'
	passwordInput.CharLimit = 100
	passwordInput.Width = 40

	return LoginModel{
		usernameInput: usernameInput,
		passwordInput: passwordInput,
		focusIndex:    0,
	}
}

func (m LoginModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m LoginModel) Update(msg tea.Msg) (LoginModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "shift+tab", "down", "up":
			return m.handleFocusChange(msg.String()), nil
		}
	}

	// Update the focused input
	var cmd tea.Cmd
	if m.focusIndex == 0 {
		m.usernameInput, cmd = m.usernameInput.Update(msg)
	} else {
		m.passwordInput, cmd = m.passwordInput.Update(msg)
	}

	return m, cmd
}

func (m LoginModel) handleFocusChange(key string) LoginModel {
	if key == "tab" || key == "down" {
		m.focusIndex = (m.focusIndex + 1) % 2
	} else {
		m.focusIndex = (m.focusIndex + 1) % 2
	}

	if m.focusIndex == 0 {
		m.usernameInput.Focus()
		m.passwordInput.Blur()
	} else {
		m.usernameInput.Blur()
		m.passwordInput.Focus()
	}

	return m
}

func (m LoginModel) View() string {
	var b strings.Builder

	b.WriteString(TitleStyle.Render("AccelByte Login"))
	b.WriteString("\n\n")

	b.WriteString(LabelStyle.Render("Username/Email:"))
	b.WriteString("\n")
	b.WriteString(m.usernameInput.View())
	b.WriteString("\n\n")

	b.WriteString(LabelStyle.Render("Password:"))
	b.WriteString("\n")
	b.WriteString(m.passwordInput.View())
	b.WriteString("\n\n")

	if m.err != nil {
		b.WriteString(ErrorStyle.Render(fmt.Sprintf("Error: %v", m.err)))
		b.WriteString("\n\n")
	}

	if m.loading {
		b.WriteString("Logging in...")
	} else {
		b.WriteString(HelpStyle.Render("Press Enter to login | Tab to switch fields | Ctrl+C to quit"))
	}

	return b.String()
}

func (m LoginModel) Username() string {
	return m.usernameInput.Value()
}

func (m LoginModel) Password() string {
	return m.passwordInput.Value()
}

func (m LoginModel) SetError(err error) LoginModel {
	m.err = err
	m.loading = false
	return m
}

func (m LoginModel) SetLoading(loading bool) LoginModel {
	m.loading = loading
	return m
}

func (m LoginModel) Reset() LoginModel {
	m.usernameInput.SetValue("")
	m.passwordInput.SetValue("")
	m.err = nil
	m.loading = false
	m.focusIndex = 0
	m.usernameInput.Focus()
	m.passwordInput.Blur()
	return m
}
