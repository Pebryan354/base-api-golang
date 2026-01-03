package services

import (
	"base-api-golang/models"
	"base-api-golang/repositories"
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Register(input models.User) (models.User, error)
	Login(email, password string) (string, error)
}

type authService struct {
	repository repositories.UserRepository
}

func NewAuthService(repository repositories.UserRepository) AuthService {
	return &authService{repository}
}

func (s *authService) Register(input models.User) (models.User, error) {
	// Hash Password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return input, err
	}
	input.Password = string(hashedPassword)

	newUser, err := s.repository.CreateUser(input)
	return newUser, err
}

func (s *authService) Login(email, password string) (string, error) {
	user, err := s.repository.FindByEmail(email)
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	// Compare Password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	// Generate JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(time.Hour * 24).Unix(), // Expire 24 jam
	})

	tokenString, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
