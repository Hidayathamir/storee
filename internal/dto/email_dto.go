package dto

type SendVerificationEmailRequest struct {
	To    string
	Name  string
	Token string
}
