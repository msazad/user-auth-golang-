package service

import (
	"errors"
	"fmt"
	"time"

	"userauth/src/models"
	repository "userauth/src/repository"

	"github.com/golang-jwt/jwt"
	"github.com/spf13/viper"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService struct{}

func (s *UserService) Signup(email, password, name string) (*models.User,error) {
	var existingUser models.User
	if err := repository.IPgSQLRepo.FindOneWhere(&existingUser, "email = ?", email); err == nil {
		return nil,errors.New("user already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil,fmt.Errorf("error hashing password: %w", err)
	}

	user := models.User{
		Email:    email,
		Password: string(hashedPassword),
		Name:     name,
	}

	if err := repository.IPgSQLRepo.Insert(&user); err != nil {
		return nil,fmt.Errorf("error saving user: %w", err)
	}

	return &user,nil
}

func (s *UserService) Login(email, password string) (string, models.User, error) {
	var user models.User
	if err := repository.IPgSQLRepo.FindOneWhere(&user, "email = ?", email); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", user, errors.New("user not found")
		}
		return "", user, fmt.Errorf("error finding user: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", user, errors.New("incorrect password")
	}

	tokenString, err := s.GenerateJWT(user.ID, user.Email)
	if err != nil {
		return "", user, fmt.Errorf("error generating JWT: %w", err)
	}

	return tokenString, user, nil
}

func (s *UserService) GenerateJWT(userID uint, email string) (string, error) {
	expiration, err := time.ParseDuration(viper.GetString("jwt.expiration"))
	if err != nil {
		return "", err
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":    userID,
		"email": email,				
		"exp": time.Now().Add(expiration).Unix(),
	})

	tokenString, err := token.SignedString([]byte(viper.GetString("jwt.secret")))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
