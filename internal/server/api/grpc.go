// Package api предоставляет обработчики gRPC API для сервера GophKeeper.
// Реализует интерфейс GophKeeperServer и обрабатывает клиентские запросы.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"gophkeeper/internal/models"
	"gophkeeper/internal/server/db"
	"gophkeeper/internal/server/service"
	"gophkeeper/pkg/proto"
)

// Server реализует интерфейс GophKeeperServer
type Server struct {
	proto.GophKeeperServer
	service *service.Service
}

// NewServer создает новый gRPC сервер
func NewServer(svc *service.Service) *Server {
	return &Server{
		service: svc,
	}
}

// extractToken извлекает JWT токен из gRPC метаданных
func (s *Server) extractToken(ctx context.Context) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", status.Error(codes.Unauthenticated, "missing metadata")
	}

	tokens := md.Get("authorization")
	if len(tokens) == 0 {
		return "", status.Error(codes.Unauthenticated, "missing authorization token")
	}

	return tokens[0], nil
}

// authenticate проверяет JWT токен и возвращает ID пользователя
func (s *Server) authenticate(ctx context.Context) (string, error) {
	token, err := s.extractToken(ctx)
	if err != nil {
		return "", err
	}

	userID, err := s.service.VerifyToken(token)
	if err != nil {
		return "", status.Error(codes.Unauthenticated, "invalid or expired token")
	}

	return userID, nil
}

// Обработчики аутентификации

// Register обрабатывает регистрацию пользователя
func (s *Server) Register(ctx context.Context, req *proto.RegisterRequest) (*proto.RegisterResponse, error) {
	if req.Username == "" || req.Password == "" || req.Email == "" {
		return nil, status.Error(codes.InvalidArgument, "username, password, and email are required")
	}

	userID, token, err := s.service.RegisterUser(ctx, req.Username, req.Email, req.Password)
	if err != nil {
		if errors.Is(err, db.ErrUserExists) {
			return nil, status.Error(codes.AlreadyExists, "user already exists")
		}
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to register user: %v", err))
	}

	return &proto.RegisterResponse{
		UserId:  userID,
		Token:   token,
		Message: "registration successful",
	}, nil
}

// Login обрабатывает аутентификацию пользователя
func (s *Server) Login(ctx context.Context, req *proto.LoginRequest) (*proto.LoginResponse, error) {
	if req.Username == "" || req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "username and password are required")
	}

	userID, token, requiresOTP, otpSecret, err := s.service.LoginUser(ctx, req.Username, req.Password, req.OtpCode)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			return nil, status.Error(codes.Unauthenticated, "invalid credentials")
		}
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to login: %v", err))
	}

	return &proto.LoginResponse{
		UserId:      userID,
		Token:       token,
		RequiresOtp: requiresOTP,
		OtpSecret:   otpSecret,
	}, nil
}

// Обработчики операций с данными

// CreateItem обрабатывает создание нового элемента данных
func (s *Server) CreateItem(ctx context.Context, req *proto.CreateItemRequest) (*proto.CreateItemResponse, error) {
	userID, err := s.authenticate(ctx)
	if err != nil {
		return nil, err
	}

	if req.Item == nil {
		return nil, status.Error(codes.InvalidArgument, "item is required")
	}

	// Извлекаем данные в зависимости от типа
	var data interface{}
	itemType := convertProtoItemType(req.Item.Type)

	switch req.Item.Type {
	case proto.ItemType_CREDENTIALS:
		data = &models.CredentialsData{
			Login:    req.Item.Credentials.Login,
			Password: req.Item.Credentials.Password,
			URL:      req.Item.Credentials.Url,
		}
	case proto.ItemType_TEXT:
		data = &models.TextData{
			Content: req.Item.Text.Content,
		}
	case proto.ItemType_BINARY:
		data = &models.BinaryData{
			Content:  req.Item.Binary.Content,
			Filename: req.Item.Binary.Filename,
			MimeType: req.Item.Binary.MimeType,
		}
	case proto.ItemType_CARD:
		data = &models.CardData{
			Number:     req.Item.Card.Number,
			HolderName: req.Item.Card.HolderName,
			ExpiryDate: req.Item.Card.ExpiryDate,
			CVV:        req.Item.Card.Cvv,
			BankName:   req.Item.Card.BankName,
		}
	default:
		return nil, status.Error(codes.InvalidArgument, "invalid item type")
	}

	item, err := s.service.CreateItem(ctx, userID, itemType, req.Item.Name, req.Item.Metadata, data)
	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to create item: %v", err))
	}

	return &proto.CreateItemResponse{
		Id:        item.ID,
		Version:   item.Version,
		CreatedAt: &item.CreatedAt,
	}, nil
}

// UpdateItem обрабатывает обновление существующего элемента данных
func (s *Server) UpdateItem(ctx context.Context, req *proto.UpdateItemRequest) (*proto.UpdateItemResponse, error) {
	userID, err := s.authenticate(ctx)
	if err != nil {
		return nil, err
	}

	if req.Item == nil {
		return nil, status.Error(codes.InvalidArgument, "item is required")
	}

	// Извлекаем данные в зависимости от типа
	var data interface{}
	itemType := convertProtoItemType(req.Item.Type)

	switch req.Item.Type {
	case proto.ItemType_CREDENTIALS:
		data = &models.CredentialsData{
			Login:    req.Item.Credentials.Login,
			Password: req.Item.Credentials.Password,
			URL:      req.Item.Credentials.Url,
		}
	case proto.ItemType_TEXT:
		data = &models.TextData{
			Content: req.Item.Text.Content,
		}
	case proto.ItemType_BINARY:
		data = &models.BinaryData{
			Content:  req.Item.Binary.Content,
			Filename: req.Item.Binary.Filename,
			MimeType: req.Item.Binary.MimeType,
		}
	case proto.ItemType_CARD:
		data = &models.CardData{
			Number:     req.Item.Card.Number,
			HolderName: req.Item.Card.HolderName,
			ExpiryDate: req.Item.Card.ExpiryDate,
			CVV:        req.Item.Card.Cvv,
			BankName:   req.Item.Card.BankName,
		}
	default:
		return nil, status.Error(codes.InvalidArgument, "invalid item type")
	}

	item, err := s.service.UpdateItem(ctx, userID, req.Item.Id, req.ClientVersion, itemType, req.Item.Name, req.Item.Metadata, data)
	if err != nil {
		if errors.Is(err, db.ErrVersionConflict) {
			// Получаем текущую серверную версию
			serverItem, _, getErr := s.service.GetItem(ctx, userID, req.Item.Id)
			if getErr != nil {
				return nil, status.Error(codes.Internal, "version conflict occurred")
			}
			protoItem := convertToProtoItem(serverItem, nil)
			return &proto.UpdateItemResponse{
				Conflict:   true,
				ServerItem: protoItem,
			}, nil
		}
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to update item: %v", err))
	}

	return &proto.UpdateItemResponse{
		Version:   item.Version,
		UpdatedAt: &item.UpdatedAt,
		Conflict:  false,
	}, nil
}

// DeleteItem обрабатывает удаление элемента данных
func (s *Server) DeleteItem(ctx context.Context, req *proto.DeleteItemRequest) (*proto.DeleteItemResponse, error) {
	userID, err := s.authenticate(ctx)
	if err != nil {
		return nil, err
	}

	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "item ID is required")
	}

	err = s.service.DeleteItem(ctx, userID, req.Id, req.ClientVersion)
	if err != nil {
		if errors.Is(err, db.ErrVersionConflict) {
			return &proto.DeleteItemResponse{
				Success: false,
				Message: "version conflict",
			}, nil
		}
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to delete item: %v", err))
	}

	return &proto.DeleteItemResponse{
		Success: true,
		Message: "item deleted successfully",
	}, nil
}

// GetItem обрабатывает получение единичного элемента данных
func (s *Server) GetItem(ctx context.Context, req *proto.GetItemRequest) (*proto.GetItemResponse, error) {
	userID, err := s.authenticate(ctx)
	if err != nil {
		return nil, err
	}

	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "item ID is required")
	}

	item, data, err := s.service.GetItem(ctx, userID, req.Id)
	if err != nil {
		if errors.Is(err, db.ErrItemNotFound) {
			return nil, status.Error(codes.NotFound, "item not found")
		}
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to get item: %v", err))
	}

	protoItem := convertToProtoItem(item, data)
	return &proto.GetItemResponse{
		Item: protoItem,
	}, nil
}

// ListItems обрабатывает получение всех элементов данных для пользователя
func (s *Server) ListItems(ctx context.Context, req *proto.ListItemsRequest) (*proto.ListItemsResponse, error) {
	userID, err := s.authenticate(ctx)
	if err != nil {
		return nil, err
	}

	itemType := convertProtoItemType(req.Type)
	items, err := s.service.ListItems(ctx, userID, itemType)
	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to list items: %v", err))
	}

	protoItems := make([]*proto.DataItem, 0, len(items))
	for _, item := range items {
		protoItems = append(protoItems, convertToProtoItem(item, nil))
	}

	return &proto.ListItemsResponse{
		Items:      protoItems,
		TotalCount: int32(len(protoItems)),
	}, nil
}

// SyncData обрабатывает синхронизацию данных между клиентом и сервером
func (s *Server) SyncData(ctx context.Context, req *proto.SyncDataRequest) (*proto.SyncDataResponse, error) {
	userID, err := s.authenticate(ctx)
	if err != nil {
		return nil, err
	}

	lastSyncTime := time.Time{}
	if req.LastSyncTime != nil {
		lastSyncTime = *req.LastSyncTime
	}

	// Конвертируем proto элементы в модельные элементы
	clientItems := make([]*models.DataItem, 0, len(req.ClientItems))
	for _, protoItem := range req.ClientItems {
		// Сериализуем поле данных в JSON для хранения
		var dataJSON []byte
		switch protoItem.Type {
		case proto.ItemType_CREDENTIALS:
			dataJSON, _ = json.Marshal(protoItem.Credentials)
		case proto.ItemType_TEXT:
			dataJSON, _ = json.Marshal(protoItem.Text)
		case proto.ItemType_BINARY:
			dataJSON, _ = json.Marshal(protoItem.Binary)
		case proto.ItemType_CARD:
			dataJSON, _ = json.Marshal(protoItem.Card)
		}

		item := &models.DataItem{
			ID:            protoItem.Id,
			UserID:        userID,
			Type:          convertProtoItemType(protoItem.Type),
			Name:          protoItem.Name,
			Metadata:      protoItem.Metadata,
			Version:       protoItem.Version,
			Deleted:       protoItem.Deleted,
			EncryptedData: dataJSON,
		}
		if protoItem.CreatedAt != nil {
			item.CreatedAt = *protoItem.CreatedAt
		}
		if protoItem.UpdatedAt != nil {
			item.UpdatedAt = *protoItem.UpdatedAt
		}
		clientItems = append(clientItems, item)
	}

	serverItems, syncTime, conflicts, err := s.service.SyncData(ctx, userID, lastSyncTime, clientItems)
	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to sync data: %v", err))
	}

	protoItems := make([]*proto.DataItem, 0, len(serverItems))
	for _, item := range serverItems {
		protoItems = append(protoItems, convertToProtoItem(item, nil))
	}

	return &proto.SyncDataResponse{
		ServerItems: protoItems,
		SyncTime:    &syncTime,
		Conflicts:   conflicts,
	}, nil
}

// Вспомогательные функции

func convertProtoItemType(protoType proto.ItemType) models.ItemType {
	switch protoType {
	case proto.ItemType_CREDENTIALS:
		return models.ItemTypeCredentials
	case proto.ItemType_TEXT:
		return models.ItemTypeText
	case proto.ItemType_BINARY:
		return models.ItemTypeBinary
	case proto.ItemType_CARD:
		return models.ItemTypeCard
	default:
		return ""
	}
}

func convertToProtoItemType(modelType models.ItemType) proto.ItemType {
	switch modelType {
	case models.ItemTypeCredentials:
		return proto.ItemType_CREDENTIALS
	case models.ItemTypeText:
		return proto.ItemType_TEXT
	case models.ItemTypeBinary:
		return proto.ItemType_BINARY
	case models.ItemTypeCard:
		return proto.ItemType_CARD
	default:
		return proto.ItemType_ITEM_TYPE_UNSPECIFIED
	}
}

func convertToProtoItem(item *models.DataItem, data interface{}) *proto.DataItem {
	protoItem := &proto.DataItem{
		Id:        item.ID,
		UserId:    item.UserID,
		Type:      convertToProtoItemType(item.Type),
		Name:      item.Name,
		Metadata:  item.Metadata,
		Version:   item.Version,
		Deleted:   item.Deleted,
		CreatedAt: &item.CreatedAt,
		UpdatedAt: &item.UpdatedAt,
	}

	if data != nil {
		switch d := data.(type) {
		case *models.CredentialsData:
			protoItem.Credentials = &proto.CredentialsData{
				Login:    d.Login,
				Password: d.Password,
				Url:      d.URL,
			}
		case *models.TextData:
			protoItem.Text = &proto.TextData{
				Content: d.Content,
			}
		case *models.BinaryData:
			protoItem.Binary = &proto.BinaryData{
				Content:  d.Content,
				Filename: d.Filename,
				MimeType: d.MimeType,
			}
		case *models.CardData:
			protoItem.Card = &proto.CardData{
				Number:     d.Number,
				HolderName: d.HolderName,
				ExpiryDate: d.ExpiryDate,
				Cvv:        d.CVV,
				BankName:   d.BankName,
			}
		}
	}

	return protoItem
}

// RegisterServer регистрирует gRPC сервер с предоставленным экземпляром gRPC сервера
func RegisterServer(grpcServer *grpc.Server, server *Server) {
	// Заглушка
}
