package models

type AuthResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token,omitempty"` // omitempty omit field if empty.
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}


type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}