package screens

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	primaryColor   = lipgloss.Color("39")  // Blue
	secondaryColor = lipgloss.Color("240") // Gray
	errorColor     = lipgloss.Color("196") // Red
	successColor   = lipgloss.Color("46")  // Green

	// Title style
	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(primaryColor).
			MarginBottom(1)

	// Input label style
	LabelStyle = lipgloss.NewStyle().
			Foreground(secondaryColor)

	// Error message style
	ErrorStyle = lipgloss.NewStyle().
			Foreground(errorColor).
			Bold(true)

	// Success message style
	SuccessStyle = lipgloss.NewStyle().
			Foreground(successColor)

	// Menu item style
	MenuItemStyle = lipgloss.NewStyle().
			PaddingLeft(2)

	// Selected menu item style
	SelectedMenuItemStyle = lipgloss.NewStyle().
				PaddingLeft(2).
				Foreground(primaryColor).
				Bold(true)

	// Box style for results
	BoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(primaryColor).
			Padding(1, 2).
			MarginTop(1)

	// Help text style
	HelpStyle = lipgloss.NewStyle().
			Foreground(secondaryColor).
			MarginTop(1)
)
