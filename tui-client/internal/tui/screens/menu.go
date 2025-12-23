package screens

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type MenuAction int

const (
	ActionNone MenuAction = iota
	ActionCallHello
	ActionSendEvent
	ActionLogout
	ActionExit
)

type MenuModel struct {
	choices  []string
	cursor   int
	username string
}

func NewMenuModel() MenuModel {
	return MenuModel{
		choices: []string{
			"Call /v1/hello endpoint",
			"Send UserLoggedIn Event",
			"Logout",
			"Exit",
		},
		cursor: 0,
	}
}

func (m MenuModel) Init() tea.Cmd {
	return nil
}

func (m MenuModel) Update(msg tea.Msg) (MenuModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
		}
	}

	return m, nil
}

func (m MenuModel) View() string {
	var b strings.Builder

	b.WriteString(TitleStyle.Render("Main Menu"))
	if m.username != "" {
		b.WriteString(SuccessStyle.Render(" (logged in as " + m.username + ")"))
	}
	b.WriteString("\n\n")

	for i, choice := range m.choices {
		cursor := " "
		style := MenuItemStyle
		if m.cursor == i {
			cursor = ">"
			style = SelectedMenuItemStyle
		}
		b.WriteString(cursor + style.Render(choice) + "\n")
	}

	b.WriteString("\n")
	b.WriteString(HelpStyle.Render("Use arrow keys or j/k to navigate | Enter to select | Ctrl+C to quit"))

	return b.String()
}

func (m MenuModel) SelectedAction() MenuAction {
	switch m.cursor {
	case 0:
		return ActionCallHello
	case 1:
		return ActionSendEvent
	case 2:
		return ActionLogout
	case 3:
		return ActionExit
	default:
		return ActionNone
	}
}

func (m MenuModel) SetUsername(username string) MenuModel {
	m.username = username
	return m
}
