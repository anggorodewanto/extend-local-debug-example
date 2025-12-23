package tui

import "tui-client/internal/model"

// LoginSuccessMsg is sent when login succeeds
type LoginSuccessMsg struct {
	Token    string
	Username string
}

// LoginErrorMsg is sent when login fails
type LoginErrorMsg struct {
	Err error
}

// APIResponseMsg is sent when API call succeeds
type APIResponseMsg struct {
	Response *model.HelloResponse
}

// APIErrorMsg is sent when API call fails
type APIErrorMsg struct {
	Err error
}
