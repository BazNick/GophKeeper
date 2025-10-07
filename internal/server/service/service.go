// Package service предоставляет слой бизнес-логики для сервера GophKeeper.
// Координирует операции между базой данных, аутентификацией и слоями шифрования.
package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"gophkeeper/internal/crypto"
	"gophkeeper/internal/models"
	"gophkeeper/internal/server/auth"
	"gophkeeper/internal/server/db"
)

var (
	// ErrUnauthorized возвращается при ошибке аутентификации
	ErrUnauthorized = errors.New("unauthorized")
	// ErrInvalidCredentials возвращается при неверных учетных данных для входа
	ErrInvalidCredentials = errors.New("invalid credentials")
)

// Service предоставляет операции бизнес-логики
type Service struct {
	store      *db.Store
	jwtManager *auth.JWTManager
	otpManager *auth.OTPManager
	encryptor  *crypto.Encryptor
}

// NewService создает новый экземпляр сервиса
func NewService(store *db.Store, jwtManager *auth.JWTManager, encryptionKey []byte) (*Service, error) {
	encryptor, err := crypto.NewEncryptor(encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create encryptor: %w", err)
	}

	return &Service{
		store:      store,
		jwtManager: jwtManager,
		otpManager: auth.NewOTPManager(),
		encryptor:  encryptor,
	}, nil
}

// Операции аутентификации

// RegisterUser регистрирует нового пользователя
func (s *Service) RegisterUser(ctx context.Context, username, email, password string) (string, string, error) {
	passwordHash, err := crypto.HashPassword(password)
	if err != nil {
		return "", "", fmt.Errorf("failed to hash password: %w", err)
	}

	user := &models.User{
		Username:     username,
		Email:        email,
		PasswordHash: passwordHash,
		OTPEnabled:   false,
	}

	if err := s.store.CreateUser(ctx, user); err != nil {
		if errors.Is(err, db.ErrUserExists) {
			return "", "", err
		}
		return "", "", fmt.Errorf("failed to create user: %w", err)
	}

	token, err := s.jwtManager.Generate(user.ID, user.Username)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate token: %w", err)
	}

	return user.ID, token, nil
}

// LoginUser аутентифицирует пользователя и возвращает JWT токен
func (s *Service) LoginUser(ctx context.Context, username, password, otpCode string) (string, string, bool, string, error) {
	user, err := s.store.GetUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, db.ErrUserNotFound) {
			return "", "", false, "", ErrInvalidCredentials
		}
		return "", "", false, "", fmt.Errorf("failed to get user: %w", err)
	}

	valid, err := crypto.VerifyPassword(password, user.PasswordHash)
	if err != nil {
		return "", "", false, "", fmt.Errorf("failed to verify password: %w", err)
	}
	if !valid {
		return "", "", false, "", ErrInvalidCredentials
	}

	if user.OTPEnabled {
		if otpCode == "" {
			return "", "", true, "", nil 
		}

		valid, err := s.otpManager.ValidateOTP(otpCode, user.OTPSecret)
		if err != nil || !valid {
			return "", "", false, "", fmt.Errorf("invalid OTP code")
		}
	}

	token, err := s.jwtManager.Generate(user.ID, user.Username)
	if err != nil {
		return "", "", false, "", fmt.Errorf("failed to generate token: %w", err)
	}

	return user.ID, token, false, "", nil
}

// EnableOTP включает двухфакторную аутентификацию для пользователя
func (s *Service) EnableOTP(ctx context.Context, userID string) (string, string, error) {
	user, err := s.store.GetUserByID(ctx, userID)
	if err != nil {
		return "", "", fmt.Errorf("failed to get user: %w", err)
	}

	secret, err := s.otpManager.GenerateSecret(user.Username)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate OTP secret: %w", err)
	}

	if err := s.store.UpdateUserOTP(ctx, userID, secret, true); err != nil {
		return "", "", fmt.Errorf("failed to update user OTP: %w", err)
	}

	qrURL := s.otpManager.GenerateQRCode(user.Username, secret)

	return secret, qrURL, nil
}

// Операции с данными

// CreateItem создает новый зашифрованный элемент данных
func (s *Service) CreateItem(ctx context.Context, userID string, itemType models.ItemType, name, metadata string, data interface{}) (*models.DataItem, error) {
	dataJSON, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal data: %w", err)
	}

	encryptedData, nonce, err := s.encryptor.Encrypt(dataJSON)
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt data: %w", err)
	}

	item := &models.DataItem{
		UserID:          userID,
		Type:            itemType,
		Name:            name,
		Metadata:        metadata,
		EncryptedData:   encryptedData,
		EncryptionNonce: nonce,
		Version:         1,
		Deleted:         false,
	}

	if err := s.store.CreateDataItem(ctx, item); err != nil {
		return nil, fmt.Errorf("failed to create item: %w", err)
	}

	return item, nil
}

// UpdateItem обновляет существующий элемент данных
func (s *Service) UpdateItem(ctx context.Context, userID string, itemID string, currentVersion int64, itemType models.ItemType, name, metadata string, data interface{}) (*models.DataItem, error) {
	dataJSON, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal data: %w", err)
	}

	encryptedData, nonce, err := s.encryptor.Encrypt(dataJSON)
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt data: %w", err)
	}

	item := &models.DataItem{
		ID:              itemID,
		UserID:          userID,
		Type:            itemType,
		Name:            name,
		Metadata:        metadata,
		EncryptedData:   encryptedData,
		EncryptionNonce: nonce,
		Deleted:         false,
	}

	if err := s.store.UpdateDataItem(ctx, item, currentVersion); err != nil {
		return nil, fmt.Errorf("failed to update item: %w", err)
	}

	return item, nil
}

// DeleteItem выполняет удаление элемента данных
func (s *Service) DeleteItem(ctx context.Context, userID string, itemID string, currentVersion int64) error {
	if err := s.store.DeleteDataItem(ctx, itemID, userID, currentVersion); err != nil {
		return fmt.Errorf("failed to delete item: %w", err)
	}
	return nil
}

// GetItem получает и дешифрует элемент данных
func (s *Service) GetItem(ctx context.Context, userID string, itemID string) (*models.DataItem, interface{}, error) {
	item, err := s.store.GetDataItem(ctx, itemID, userID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get item: %w", err)
	}

	decryptedData, err := s.encryptor.Decrypt(item.EncryptedData, item.EncryptionNonce)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to decrypt data: %w", err)
	}

	var data interface{}
	switch item.Type {
	case models.ItemTypeCredentials:
		data = &models.CredentialsData{}
	case models.ItemTypeText:
		data = &models.TextData{}
	case models.ItemTypeBinary:
		data = &models.BinaryData{}
	case models.ItemTypeCard:
		data = &models.CardData{}
	default:
		return nil, nil, fmt.Errorf("unknown item type: %s", item.Type)
	}

	if err := json.Unmarshal(decryptedData, data); err != nil {
		return nil, nil, fmt.Errorf("failed to unmarshal data: %w", err)
	}

	return item, data, nil
}

// ListItems получает все элементы данных для пользователя
func (s *Service) ListItems(ctx context.Context, userID string, itemType models.ItemType) ([]*models.DataItem, error) {
	items, err := s.store.ListDataItems(ctx, userID, itemType)
	if err != nil {
		return nil, fmt.Errorf("failed to list items: %w", err)
	}
	return items, nil
}

// SyncData синхронизирует данные между клиентом и сервером
func (s *Service) SyncData(ctx context.Context, userID string, lastSyncTime time.Time, clientItems []*models.DataItem) ([]*models.DataItem, time.Time, []string, error) {
	serverItems, err := s.store.GetDataItemsModifiedSince(ctx, userID, lastSyncTime)
	if err != nil {
		return nil, time.Time{}, nil, fmt.Errorf("failed to get modified items: %w", err)
	}

	var conflicts []string
	for _, clientItem := range clientItems {
		serverItem, err := s.store.GetDataItem(ctx, clientItem.ID, userID)
		if err != nil && !errors.Is(err, db.ErrItemNotFound) {
			return nil, time.Time{}, nil, fmt.Errorf("failed to get item: %w", err)
		}

		if errors.Is(err, db.ErrItemNotFound) {
			if err := s.store.CreateDataItem(ctx, clientItem); err != nil {
				return nil, time.Time{}, nil, fmt.Errorf("failed to create item: %w", err)
			}
		} else {
			if serverItem.UpdatedAt.After(clientItem.UpdatedAt) {
				conflicts = append(conflicts, clientItem.ID)
			} else {
				if err := s.store.UpdateDataItem(ctx, clientItem, serverItem.Version); err != nil {
					if errors.Is(err, db.ErrVersionConflict) {
						conflicts = append(conflicts, clientItem.ID)
					} else {
						return nil, time.Time{}, nil, fmt.Errorf("failed to update item: %w", err)
					}
				}
			}
		}
	}

	syncTime := time.Now()
	return serverItems, syncTime, conflicts, nil
}

// VerifyToken проверяет JWT токен и возвращает ID пользователя
func (s *Service) VerifyToken(token string) (string, error) {
	claims, err := s.jwtManager.Verify(token)
	if err != nil {
		return "", ErrUnauthorized
	}
	return claims.UserID, nil
}
