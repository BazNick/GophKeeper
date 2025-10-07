// Package auth предоставляет функциональность аутентификации и авторизации для сервера GophKeeper.
// Реализует аутентификацию на основе JWT токенов и поддержку OTP (одноразовых паролей) для двухфакторной аутентификации.
package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/pquerna/otp/totp"
)

const (
	// DefaultTokenDuration - продолжительность по умолчанию для JWT токенов
	DefaultTokenDuration = 24 * time.Hour
	// OTPIssuer - имя издателя для OTP токенов
	OTPIssuer = "GophKeeper"
)

var (
	// ErrInvalidToken возвращается когда токен недействителен
	ErrInvalidToken = errors.New("invalid token")
	// ErrTokenExpired возвращается когда токен истек
	ErrTokenExpired = errors.New("token expired")
	// ErrInvalidOTP возвращается когда код OTP недействителен
	ErrInvalidOTP = errors.New("invalid OTP code")
)

// Claims представляет JWT claims для аутентификации
type Claims struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// JWTManager обрабатывает создание и валидацию JWT токенов
type JWTManager struct {
	secretKey     []byte
	tokenDuration time.Duration
}

// NewJWTManager создает новый JWTManager с предоставленным секретным ключом
func NewJWTManager(secretKey string, tokenDuration time.Duration) *JWTManager {
	if tokenDuration == 0 {
		tokenDuration = DefaultTokenDuration
	}
	return &JWTManager{
		secretKey:     []byte(secretKey),
		tokenDuration: tokenDuration,
	}
}

// Generate генерирует новый JWT токен для указанного пользователя
func (m *JWTManager) Generate(userID, username string) (string, error) {
	claims := Claims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(m.tokenDuration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    OTPIssuer,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(m.secretKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return tokenString, nil
}

// Verify проверяет JWT токен и возвращает claims
func (m *JWTManager) Verify(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return m.secretKey, nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

// OTPManager обрабатывает генерацию и валидацию OTP для двухфакторной аутентификации
type OTPManager struct{}

// NewOTPManager создает новый OTPManager
func NewOTPManager() *OTPManager {
	return &OTPManager{}
}

// GenerateSecret генерирует новый OTP секрет для пользователя
func (m *OTPManager) GenerateSecret(username string) (string, error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      OTPIssuer,
		AccountName: username,
	})
	if err != nil {
		return "", fmt.Errorf("failed to generate OTP secret: %w", err)
	}
	return key.Secret(), nil
}

// ValidateOTP валидирует код OTP
func (m *OTPManager) ValidateOTP(code, secret string) (bool, error) {
	valid := totp.Validate(code, secret)
	if !valid {
		return false, ErrInvalidOTP
	}
	return true, nil
}

// GenerateQRCode генерирует URL QR-кода для настройки OTP
func (m *OTPManager) GenerateQRCode(username, secret string) string {
	return fmt.Sprintf("otpauth://totp/%s:%s?secret=%s&issuer=%s",
		OTPIssuer, username, secret, OTPIssuer)
}
