package service

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/maxzycon/desent-test/internal/api/dto"
	"github.com/maxzycon/desent-test/internal/api/middleware"
	"github.com/maxzycon/desent-test/internal/api/models"
	"github.com/maxzycon/desent-test/pkg/errors"
	"golang.org/x/crypto/bcrypt"
)

type CustomClaims struct {
	jwt.StandardClaims
	UserID    int64  `json:"user_id"`
	TokenType string `json:"token_type"`
}

func (s *globalservice) Login(ctx context.Context, req *dto.LoginRequest) (token string, err error) {
	if req.Password != "password" || req.Email != "admin" {
		return "", errors.ErrUnauthorized
	}

	return "dummy-token", nil
}

func (s *globalservice) GenerateTokenLoginGoogle(ctx context.Context, req *dto.GoogleUserCallback) (*dto.LoginResponse, error) {
	user, err := s.repository.FindUserByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}

	// Generate JWT token
	accessToken, expiredAccessToken, err := s.generateJWT(user.User, "access")
	if err != nil {
		return nil, err
	}

	// Generate refresh token
	refreshToken, _, err := s.generateJWT(user.User, "refresh")
	if err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         user.UserResponse,
		ExpiresIn:    24 * time.Hour,
		ExpiresAt:    expiredAccessToken,
	}, nil
}

func (s *globalservice) Register(ctx context.Context, req *dto.RegisterRequest) (*dto.RegisterResponse, error) {
	// Check if email exists
	exists, err := s.repository.CheckEmailExists(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.ErrUsernameExists
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Password: string(hashedPassword),
		Email:    req.Email,
		// CompanyID: req.CompanyID,
	}

	err = s.repository.CreateUser(ctx, user)
	if err != nil {
		return nil, err
	}

	// Generate JWT token
	token, _, err := s.generateJWT(user, "access")
	if err != nil {
		return nil, err
	}

	return &dto.RegisterResponse{
		Token:     token,
		User:      user,
		ExpiresIn: 24 * time.Hour,
	}, nil
}

func (s *globalservice) generateJWT(user *models.User, tokenType string) (string, time.Time, error) {
	// Set token expiration based on type
	var expirationTime time.Time
	if tokenType == "access" {
		expirationTime = time.Now().Add(24 * time.Hour) // 24 hours for access token
	} else {
		expirationTime = time.Now().Add(7 * 24 * time.Hour) // 7 days for refresh token
	}

	// Create JWT claims
	claims := &CustomClaims{
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: expirationTime.Unix(),
			IssuedAt:  time.Now().Unix(),
		},
		UserID:    int64(user.ID),
		TokenType: tokenType,
	}

	// Create token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Sign the token
	tokenString, err := token.SignedString([]byte(s.conf.JWT_SECRET_KEY))
	if err != nil {
		return "", time.Time{}, err
	}

	return tokenString, expirationTime, nil
}

func (s *globalservice) validateToken(tokenString string) (*CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.conf.JWT_SECRET_KEY), nil
	})
	if err != nil {
		return nil, fmt.Errorf("invalid token: %v", err)
	}

	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token claims")
}

func (s *globalservice) GetUserFromToken(ctx context.Context) (*models.User, error) {
	claims, err := middleware.GetUserFromContext(ctx)
	if err != nil {
		return nil, err
	}

	user, err := s.repository.FindUserByID(ctx, claims.ID)
	if err != nil {
		return nil, err
	}

	return user.User, nil
}

func (s *globalservice) GetProfile(ctx context.Context) (*dto.UserResponse, error) {
	claims, err := middleware.GetUserFromContext(ctx)
	if err != nil {
		return nil, err
	}

	user, err := s.repository.FindUserByID(ctx, claims.ID)
	if err != nil {
		return nil, err
	}

	return user.UserResponse, nil
}

func (s *globalservice) RefreshToken(ctx context.Context, refreshToken string) (*dto.LoginResponse, error) {
	// Parse and validate refresh token
	claims, err := s.validateToken(refreshToken)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %v", err)
	}

	// Check if token is a refresh token
	if claims.TokenType != "refresh" {
		return nil, fmt.Errorf("not a refresh token")
	}

	// Get user from claims
	user, err := s.repository.FindUserByID(ctx, int32(claims.UserID))
	if err != nil {
		return nil, fmt.Errorf("user not found: %v", err)
	}

	// Generate new access token
	accessToken, expiredAccessToken, err := s.generateJWT(user.User, "access")
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %v", err)
	}

	// Generate new refresh token
	newRefreshToken, _, err := s.generateJWT(user.User, "refresh")
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %v", err)
	}

	return &dto.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		User:         user.UserResponse,
		ExpiresIn:    24 * time.Hour,
		ExpiresAt:    expiredAccessToken,
	}, nil
}
