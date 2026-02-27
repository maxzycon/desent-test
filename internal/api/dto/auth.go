package dto

import (
	"time"

	"github.com/maxzycon/desent-test/internal/api/models"
)

type LoginRequest struct {
	Email    string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type LoginResponse struct {
	AccessToken  string        `json:"access_token"`
	RefreshToken string        `json:"refresh_token"`
	User         *UserResponse `json:"user"`
	ExpiresIn    time.Duration `json:"expires_in"`
	ExpiresAt    time.Time     `json:"expires_at"`
}

type WrapperUserResponse struct {
	User         *models.User  `json:"user"`
	UserResponse *UserResponse `json:"user_response"`
}

type UserResponse struct {
	ID          int64    `json:"id"`
	Name        string   `json:"name"`
	Email       string   `json:"email"`
	Role        string   `json:"role"`
	Permissions []string `json:"permissions"`
}

type WithdrawalInformation struct {
	BankName      *string `json:"bank_name"`
	AccountName   *string `json:"account_name"`
	AccountNumber *string `json:"account_number"`
}

type RegisterRequest struct {
	CompanyID *uint  `json:"company_id"`
	Password  string `json:"password" validate:"required,min=6"`
	Email     string `json:"email" validate:"required,email"`
}

type RegisterResponse struct {
	Token     string        `json:"token"`
	User      *models.User  `json:"user"`
	ExpiresIn time.Duration `json:"expires_in"`
}

type GoogleUserCallback struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	VerifiedEmail bool   `json:"verified_email"`
	Name          string `json:"name"`
	GivenName     string `json:"given_name"`
	FamilyName    string `json:"family_name"`
	Picture       string `json:"picture"`
}
