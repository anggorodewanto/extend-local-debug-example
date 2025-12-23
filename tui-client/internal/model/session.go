package model

type Session struct {
	AccessToken string
	IsLoggedIn  bool
	Username    string
}

func NewSession() *Session {
	return &Session{}
}

func (s *Session) Login(token, username string) {
	s.AccessToken = token
	s.IsLoggedIn = true
	s.Username = username
}

func (s *Session) Logout() {
	s.AccessToken = ""
	s.IsLoggedIn = false
	s.Username = ""
}
