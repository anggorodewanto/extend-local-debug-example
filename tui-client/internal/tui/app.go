package tui

import (
	"context"

	tea "github.com/charmbracelet/bubbletea"

	"tui-client/internal/client"
	"tui-client/internal/model"
	"tui-client/internal/tui/screens"
)

type screenState int

const (
	screenLogin screenState = iota
	screenMenu
	screenResult
)

type AppModel struct {
	currentScreen      screenState
	session            *model.Session
	authClient         *client.AuthClient
	serviceClient      *client.ServiceClient
	eventHandlerClient *client.EventHandlerClient
	clientID           string

	// Screen models
	loginModel  screens.LoginModel
	menuModel   screens.MenuModel
	resultModel screens.ResultModel
}

func NewAppModel(authClient *client.AuthClient, serviceClient *client.ServiceClient, eventHandlerClient *client.EventHandlerClient, clientID string) AppModel {
	return AppModel{
		currentScreen:      screenLogin,
		session:            model.NewSession(),
		authClient:         authClient,
		serviceClient:      serviceClient,
		eventHandlerClient: eventHandlerClient,
		clientID:           clientID,
		loginModel:         screens.NewLoginModel(),
		menuModel:          screens.NewMenuModel(),
		resultModel:        screens.NewResultModel(),
	}
}

func (m AppModel) Init() tea.Cmd {
	return m.loginModel.Init()
}

func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Handle global keys
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		if keyMsg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	}

	// Handle custom messages
	switch msg := msg.(type) {
	case LoginSuccessMsg:
		m.session.Login(msg.Token, msg.Username, msg.UserID, msg.Namespace)
		m.menuModel = m.menuModel.SetUsername(msg.Username)
		m.currentScreen = screenMenu
		return m, nil

	case LoginErrorMsg:
		m.loginModel = m.loginModel.SetError(msg.Err)
		return m, nil

	case APIResponseMsg:
		m.resultModel = m.resultModel.SetResponse(msg.Response)
		return m, nil

	case APIErrorMsg:
		m.resultModel = m.resultModel.SetError(msg.Err)
		return m, nil

	case EventResponseMsg:
		m.resultModel = m.resultModel.SetEventResponse(msg.Response)
		return m, nil

	case EventErrorMsg:
		m.resultModel = m.resultModel.SetError(msg.Err)
		return m, nil
	}

	// Route to current screen
	switch m.currentScreen {
	case screenLogin:
		return m.updateLogin(msg)
	case screenMenu:
		return m.updateMenu(msg)
	case screenResult:
		return m.updateResult(msg)
	}

	return m, nil
}

func (m AppModel) updateLogin(msg tea.Msg) (tea.Model, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		if keyMsg.String() == "enter" {
			username := m.loginModel.Username()
			password := m.loginModel.Password()
			if username == "" || password == "" {
				return m, nil
			}
			m.loginModel = m.loginModel.SetLoading(true)
			return m, m.loginCmd(username, password)
		}
	}

	var cmd tea.Cmd
	m.loginModel, cmd = m.loginModel.Update(msg)
	return m, cmd
}

func (m AppModel) updateMenu(msg tea.Msg) (tea.Model, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		if keyMsg.String() == "enter" {
			action := m.menuModel.SelectedAction()
			switch action {
			case screens.ActionCallHello:
				m.resultModel = m.resultModel.SetLoading(true)
				m.currentScreen = screenResult
				return m, m.callHelloCmd()
			case screens.ActionSendEvent:
				m.resultModel = m.resultModel.SetLoading(true)
				m.currentScreen = screenResult
				return m, m.sendEventCmd()
			case screens.ActionLogout:
				m.session.Logout()
				m.loginModel = m.loginModel.Reset()
				m.currentScreen = screenLogin
				return m, nil
			case screens.ActionExit:
				return m, tea.Quit
			}
		}
	}

	var cmd tea.Cmd
	m.menuModel, cmd = m.menuModel.Update(msg)
	return m, cmd
}

func (m AppModel) updateResult(msg tea.Msg) (tea.Model, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		if keyMsg.String() == "enter" || keyMsg.String() == "backspace" || keyMsg.String() == "esc" {
			m.resultModel = m.resultModel.Reset()
			m.currentScreen = screenMenu
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.resultModel, cmd = m.resultModel.Update(msg)
	return m, cmd
}

func (m AppModel) View() string {
	switch m.currentScreen {
	case screenLogin:
		return m.loginModel.View()
	case screenMenu:
		return m.menuModel.View()
	case screenResult:
		return m.resultModel.View()
	}
	return ""
}

func (m AppModel) loginCmd(username, password string) tea.Cmd {
	return func() tea.Msg {
		resp, err := m.authClient.Login(username, password)
		if err != nil {
			return LoginErrorMsg{Err: err}
		}
		return LoginSuccessMsg{
			Token:     resp.AccessToken,
			Username:  username,
			UserID:    resp.UserID,
			Namespace: resp.Namespace,
		}
	}
}

func (m AppModel) callHelloCmd() tea.Cmd {
	return func() tea.Msg {
		resp, err := m.serviceClient.CallHello(m.session.AccessToken)
		if err != nil {
			return APIErrorMsg{Err: err}
		}
		return APIResponseMsg{Response: resp}
	}
}

func (m AppModel) sendEventCmd() tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		err := m.eventHandlerClient.SendUserLoggedIn(ctx, m.session.UserID, m.session.Namespace, m.clientID)
		if err != nil {
			return EventErrorMsg{Err: err}
		}
		return EventResponseMsg{
			Response: &model.EventResponse{
				Success: true,
				Message: "UserLoggedIn event sent successfully",
			},
		}
	}
}
