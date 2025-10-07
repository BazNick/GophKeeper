// Package db предоставляет операции с базой данных для сервера GophKeeper.
// Обрабатывает все взаимодействия с PostgreSQL, включая управление пользователями и элементами данных.
package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"

	"gophkeeper/internal/models"
)

var (
	// ErrUserNotFound возвращается, когда пользователь не найден
	ErrUserNotFound = errors.New("user not found")
	// ErrUserExists возвращается, когда пользователь уже существует
	ErrUserExists = errors.New("user already exists")
	// ErrItemNotFound возвращается, когда элемент данных не найден
	ErrItemNotFound = errors.New("item not found")
	// ErrVersionConflict возвращается при конфликте версий во время обновления
	ErrVersionConflict = errors.New("version conflict")
)

// Store предоставляет методы для операций с базой данных
type Store struct {
	db *sql.DB
}

// NewStore создает новое хранилище базы данных
func NewStore(dsn string) (*Store, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	return &Store{db: db}, nil
}

// Close закрывает соединение с базой данных
func (s *Store) Close() error {
	return s.db.Close()
}

// Операции с пользователями

// CreateUser создает нового пользователя в базе данных
func (s *Store) CreateUser(ctx context.Context, user *models.User) error {
	query := `
		INSERT INTO users (id, username, email, password_hash, otp_secret, otp_enabled)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING created_at, updated_at
	`

	if user.ID == "" {
		user.ID = uuid.New().String()
	}

	err := s.db.QueryRowContext(ctx, query,
		user.ID,
		user.Username,
		user.Email,
		user.PasswordHash,
		user.OTPSecret,
		user.OTPEnabled,
	).Scan(&user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		if err.Error() == `pq: duplicate key value violates unique constraint "users_username_key"` ||
			err.Error() == `pq: duplicate key value violates unique constraint "users_email_key"` {
			return ErrUserExists
		}
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

// GetUserByUsername получает пользователя по имени пользователя
func (s *Store) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	query := `
		SELECT id, username, email, password_hash, otp_secret, otp_enabled, created_at, updated_at
		FROM users
		WHERE username = $1
	`

	user := &models.User{}
	err := s.db.QueryRowContext(ctx, query, username).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.OTPSecret,
		&user.OTPEnabled,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

// GetUserByID получает пользователя по ID
func (s *Store) GetUserByID(ctx context.Context, userID string) (*models.User, error) {
	query := `
		SELECT id, username, email, password_hash, otp_secret, otp_enabled, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	user := &models.User{}
	err := s.db.QueryRowContext(ctx, query, userID).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.OTPSecret,
		&user.OTPEnabled,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

// UpdateUserOTP обновляет настройки OTP для пользователя
func (s *Store) UpdateUserOTP(ctx context.Context, userID string, otpSecret string, otpEnabled bool) error {
	query := `
		UPDATE users
		SET otp_secret = $1, otp_enabled = $2
		WHERE id = $3
	`

	result, err := s.db.ExecContext(ctx, query, otpSecret, otpEnabled, userID)
	if err != nil {
		return fmt.Errorf("failed to update user OTP: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return ErrUserNotFound
	}

	return nil
}

// Операции с элементами данных

// CreateDataItem создает новый элемент данных в базе данных
func (s *Store) CreateDataItem(ctx context.Context, item *models.DataItem) error {
	query := `
		INSERT INTO data_items (id, user_id, type, name, metadata, encrypted_data, encryption_nonce, version, deleted)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING created_at, updated_at
	`

	if item.ID == "" {
		item.ID = uuid.New().String()
	}

	err := s.db.QueryRowContext(ctx, query,
		item.ID,
		item.UserID,
		string(item.Type),
		item.Name,
		item.Metadata,
		item.EncryptedData,
		item.EncryptionNonce,
		item.Version,
		item.Deleted,
	).Scan(&item.CreatedAt, &item.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create data item: %w", err)
	}

	return nil
}

// UpdateDataItem обновляет существующий элемент данных
func (s *Store) UpdateDataItem(ctx context.Context, item *models.DataItem, currentVersion int64) error {
	query := `
		UPDATE data_items
		SET type = $1, name = $2, metadata = $3, encrypted_data = $4, 
		    encryption_nonce = $5, deleted = $6
		WHERE id = $7 AND user_id = $8 AND version = $9
		RETURNING version, updated_at
	`

	err := s.db.QueryRowContext(ctx, query,
		string(item.Type),
		item.Name,
		item.Metadata,
		item.EncryptedData,
		item.EncryptionNonce,
		item.Deleted,
		item.ID,
		item.UserID,
		currentVersion,
	).Scan(&item.Version, &item.UpdatedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrVersionConflict
		}
		return fmt.Errorf("failed to update data item: %w", err)
	}

	return nil
}

// DeleteDataItem выполняет удаление элемента данных
func (s *Store) DeleteDataItem(ctx context.Context, itemID, userID string, currentVersion int64) error {
	query := `
		UPDATE data_items
		SET deleted = true
		WHERE id = $1 AND user_id = $2 AND version = $3
	`

	result, err := s.db.ExecContext(ctx, query, itemID, userID, currentVersion)
	if err != nil {
		return fmt.Errorf("failed to delete data item: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return ErrVersionConflict
	}

	return nil
}

// GetDataItem получает элемент данных по ID
func (s *Store) GetDataItem(ctx context.Context, itemID, userID string) (*models.DataItem, error) {
	query := `
		SELECT id, user_id, type, name, metadata, encrypted_data, encryption_nonce, 
		       version, deleted, created_at, updated_at
		FROM data_items
		WHERE id = $1 AND user_id = $2
	`

	item := &models.DataItem{}
	var itemType string

	err := s.db.QueryRowContext(ctx, query, itemID, userID).Scan(
		&item.ID,
		&item.UserID,
		&itemType,
		&item.Name,
		&item.Metadata,
		&item.EncryptedData,
		&item.EncryptionNonce,
		&item.Version,
		&item.Deleted,
		&item.CreatedAt,
		&item.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrItemNotFound
		}
		return nil, fmt.Errorf("failed to get data item: %w", err)
	}

	item.Type = models.ItemType(itemType)
	return item, nil
}

// ListDataItems получает все элементы данных для пользователя
func (s *Store) ListDataItems(ctx context.Context, userID string, itemType models.ItemType) ([]*models.DataItem, error) {
	var query string
	var args []interface{}

	if itemType == "" {
		query = `
			SELECT id, user_id, type, name, metadata, encrypted_data, encryption_nonce, 
			       version, deleted, created_at, updated_at
			FROM data_items
			WHERE user_id = $1
			ORDER BY updated_at DESC
		`
		args = []interface{}{userID}
	} else {
		query = `
			SELECT id, user_id, type, name, metadata, encrypted_data, encryption_nonce, 
			       version, deleted, created_at, updated_at
			FROM data_items
			WHERE user_id = $1 AND type = $2
			ORDER BY updated_at DESC
		`
		args = []interface{}{userID, string(itemType)}
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list data items: %w", err)
	}
	defer rows.Close()

	var items []*models.DataItem
	for rows.Next() {
		item := &models.DataItem{}
		var itemTypeStr string

		err := rows.Scan(
			&item.ID,
			&item.UserID,
			&itemTypeStr,
			&item.Name,
			&item.Metadata,
			&item.EncryptedData,
			&item.EncryptionNonce,
			&item.Version,
			&item.Deleted,
			&item.CreatedAt,
			&item.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan data item: %w", err)
		}

		item.Type = models.ItemType(itemTypeStr)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return items, nil
}

// GetDataItemsModifiedSince получает все элементы данных, измененные с указанного времени
func (s *Store) GetDataItemsModifiedSince(ctx context.Context, userID string, since time.Time) ([]*models.DataItem, error) {
	query := `
		SELECT id, user_id, type, name, metadata, encrypted_data, encryption_nonce, 
		       version, deleted, created_at, updated_at
		FROM data_items
		WHERE user_id = $1 AND updated_at > $2
		ORDER BY updated_at ASC
	`

	rows, err := s.db.QueryContext(ctx, query, userID, since)
	if err != nil {
		return nil, fmt.Errorf("failed to get modified items: %w", err)
	}
	defer rows.Close()

	var items []*models.DataItem
	for rows.Next() {
		item := &models.DataItem{}
		var itemTypeStr string

		err := rows.Scan(
			&item.ID,
			&item.UserID,
			&itemTypeStr,
			&item.Name,
			&item.Metadata,
			&item.EncryptedData,
			&item.EncryptionNonce,
			&item.Version,
			&item.Deleted,
			&item.CreatedAt,
			&item.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan data item: %w", err)
		}

		item.Type = models.ItemType(itemTypeStr)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return items, nil
}
