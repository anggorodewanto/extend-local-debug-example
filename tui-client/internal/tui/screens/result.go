package screens

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"tui-client/internal/model"
)

type ResultModel struct {
	response      *model.HelloResponse
	eventResponse *model.EventResponse
	err           error
	loading       bool
}

func NewResultModel() ResultModel {
	return ResultModel{}
}

func (m ResultModel) Init() tea.Cmd {
	return nil
}

func (m ResultModel) Update(msg tea.Msg) (ResultModel, tea.Cmd) {
	return m, nil
}

func (m ResultModel) View() string {
	var b strings.Builder

	b.WriteString(TitleStyle.Render("API Response"))
	b.WriteString("\n")

	if m.loading {
		b.WriteString("\nCalling API...")
		return b.String()
	}

	if m.err != nil {
		b.WriteString("\n")
		b.WriteString(ErrorStyle.Render(fmt.Sprintf("Error: %v", m.err)))
		b.WriteString("\n\n")
		b.WriteString(HelpStyle.Render("Press Enter or Backspace to return to menu"))
		return b.String()
	}

	if m.response != nil {
		content := fmt.Sprintf(
			"Message:   %s\nTimestamp: %s\nUser ID:   %s",
			m.response.Message,
			m.response.Timestamp,
			m.response.UserID,
		)
		b.WriteString(BoxStyle.Render(content))
		b.WriteString("\n\n")
		b.WriteString(SuccessStyle.Render("API call successful!"))
	}

	if m.eventResponse != nil {
		content := fmt.Sprintf("Result: %s", m.eventResponse.Message)
		b.WriteString(BoxStyle.Render(content))
		b.WriteString("\n\n")
		if m.eventResponse.Success {
			b.WriteString(SuccessStyle.Render("Event sent successfully!"))
		} else {
			b.WriteString(ErrorStyle.Render("Event failed to send"))
		}
	}

	b.WriteString("\n\n")
	b.WriteString(HelpStyle.Render("Press Enter or Backspace to return to menu"))

	return b.String()
}

func (m ResultModel) SetResponse(response *model.HelloResponse) ResultModel {
	m.response = response
	m.err = nil
	m.loading = false
	return m
}

func (m ResultModel) SetError(err error) ResultModel {
	m.err = err
	m.response = nil
	m.eventResponse = nil
	m.loading = false
	return m
}

func (m ResultModel) SetEventResponse(response *model.EventResponse) ResultModel {
	m.eventResponse = response
	m.response = nil
	m.err = nil
	m.loading = false
	return m
}

func (m ResultModel) SetLoading(loading bool) ResultModel {
	m.loading = loading
	return m
}

func (m ResultModel) Reset() ResultModel {
	m.response = nil
	m.eventResponse = nil
	m.err = nil
	m.loading = false
	return m
}
