package common

type VerifyTokenInput struct {
	Token string
}

type VerifyTokenOutput struct {
	UserID      string
	Frozen      bool
	Account     string
	DisplayName string
	SAATUserID  string
}
