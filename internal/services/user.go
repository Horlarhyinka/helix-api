package services

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"helix-api/internal/config"
	iCache "helix-api/internal/interfaces/cache"
	iRepo "helix-api/internal/interfaces/repositories"
	"helix-api/internal/models"
	"time"
	"uuid"

	"github.com/golang-jwt/jwt/v4"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	userRepo   iRepo.UserRepository
	cache      iCache.CacheClient
	log        *logrus.Entry
	authConfig config.JWTConfig
}

func NewUserService(userRepo iRepo.UserRepository, cacheClient iCache.CacheClient, cfg config.JWTConfig, log *logrus.Entry) *UserService {
	return &UserService{
		userRepo:   userRepo,
		log:        log,
		cache:      cacheClient,
		authConfig: cfg,
	}
}

// TODO: handle password pepper versioning later, to handle pepper rotation edge case
func (s *UserService) pepperPassword(_ context.Context, password string) string {
	mac := hmac.New(sha256.New, []byte(s.authConfig.Secret))
	mac.Write([]byte(password))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func (s *UserService) hashPassword(_ context.Context, password string) (string, error) {
	hashB, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashB), nil
}

func (s *UserService) hashPasswordWithPepper(ctx context.Context, password string) (string, error) {
	peppered := s.pepperPassword(ctx, password)
	hashed, err := s.hashPassword(ctx, peppered)
	if err != nil {
		return "", err
	}
	return hashed, err
}

func (s *UserService) comparePasswordWithPepper(ctx context.Context, password string, hash string) error {
	peppered := s.pepperPassword(ctx, password)
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(peppered))
}

type TokenClaim struct {
	jwt.RegisteredClaims
	// extend claim later
}

func (s *UserService) generateToken(ctx context.Context, userId string) (string, error) {
	now := time.Now()
	claim := TokenClaim{
		Issuer:    s.authConfig.Issuer,
		IssuedAt:  jwt.NewNumericDate(now),
		ID:        uuid.New().String(),
		NotBefore: jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Second * time.Duration(s.authConfig.TTLSec))),
		Subject:   userId,
		Audience:  jwt.ClaimStrings{s.authConfig.Audience},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claim)
	return token.SignedString(s.authConfig.Secret)
}

type CreateUserRequest struct {
	Email     string
	Password  string
	FirstName string
	LastName  string
}

type VerifyPayload struct {
	Token  string
	TTLSec int64
}

func (s *UserService) CreateUser(ctx context.Context, req CreateUserRequest) (*models.User, *VerifyPayload, error) {
	if req.Email == "" || req.Password == "" {
		return nil, nil, ErrEmailAndPasswordRequired
	}
	// TODO: handle pepper edge cases properly
	hashed, err := s.hashPasswordWithPepper(ctx, req.Password)
	if err != nil {
		return nil, nil, err
	}
	user := models.User{
		Email:         req.Email,
		PasswordHash:  hashed,
		EmailVerified: false,
		FirstName:     req.FirstName,
		LastName:      req.LastName,
	}

	newUser, err := s.userRepo.CreateUser(ctx, user)
	if err != nil {
		if errors.Is(err, iRepo.ErrDuplicateUser) {
			fmt.Println("duplicate user spotted...")
			return nil, nil, ErrUserAlreadyExists
		}
		fmt.Println("db error occured")
		return nil, nil, err
	}
	newUser.PasswordHash = ""
	token := rand.Text()
	ttlSec := int64(60 * 15)
	s.cache.Set(ctx, getVerificationTokenCacheKey(token), newUser.ID.String(), &ttlSec)
	return &user, &VerifyPayload{
		Token:  token,
		TTLSec: ttlSec,
	}, nil
}

func getVerificationTokenCacheKey(token string) string {
	return "email_verification:" + token
}

type LoginRequest struct {
	Email    string
	Password string
}

type LoginResponse struct {
	User         *models.User
	AccessToken  string
	RefreshToken string
}

func (s *UserService) Login(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	if req.Email == "" || req.Password == "" {
		return nil, ErrEmailAndPasswordRequired
	}
	targetUser, err := s.userRepo.GetUserByEmail(ctx, req.Email, &iRepo.UserOption{SelectPassword: true})
	if err != nil {
		if errors.Is(err, iRepo.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	if err := s.comparePasswordWithPepper(ctx, req.Password, targetUser.PasswordHash); err != nil {
		return nil, ErrPasswordMismatch
	}
	token, err := s.generateToken(ctx, targetUser.ID.String())
	if err != nil {
		return nil, err
	}
	// Handle refresh token generation and logic here
	targetUser.PasswordHash = ""
	return &LoginResponse{
		User:        targetUser,
		AccessToken: token,
	}, nil
}
