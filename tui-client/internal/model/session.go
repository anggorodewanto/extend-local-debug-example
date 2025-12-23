package model

type Session struct {
	AccessToken string
	IsLoggedIn  bool
	Username    string
	UserID      string
	Namespace   string
}

func NewSession() *Session {
	return &Session{}
}

func (s *Session) Login(token, username, userID, namespace string) {
	s.AccessToken = token
	s.IsLoggedIn = true
	s.Username = username
	s.UserID = userID
	s.Namespace = namespace
}

func (s *Session) Logout() {
	s.AccessToken = ""
	s.IsLoggedIn = false
	s.Username = ""
	s.UserID = ""
	s.Namespace = ""
}
