package service

import (
	"errors"
	"go-auth/internal/model"
	"go-auth/internal/repository"

	"golang.org/x/crypto/bcrypt"
)
type AuthService struct {
	userRepo *repository.UserRepository
}

func NewAuthService(userRepo *repository.UserRepository) *AuthService {
	return &AuthService{userRepo}
}

func (s *AuthService) Login(email, password string) error {
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return errors.New("email tidak ditemukan")
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(password),
	)
	if err != nil {
		return errors.New("password salah")
	}

	return nil
}

func (s *AuthService) Register(email, password string) error {
	// 1. Cek email sudah ada
	_, err := s.userRepo.FindByEmail(email)
	if err == nil {
		return errors.New("email sudah terdaftar")
	}

	// 2. Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return errors.New("gagal hash password")
	}

	// 3. Simpan user
	user := &model.User{
		Email:    email,
		Password: string(hashedPassword),
	}

	return s.userRepo.Create(user)
}