// Package api предоставляет gRPC клиент для взаимодействия с сервером GophKeeper.
// Обрабатывает все сетевое взаимодействие и реализует клиентскую сторону протокола.
package api

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"

	"gophkeeper/pkg/proto"
)

// Client предоставляет методы для взаимодействия с сервером GophKeeper
type Client struct {
	conn   *grpc.ClientConn
	client proto.GophKeeperClient
	token  string
}

// NewClient создает новый API клиент
func NewClient(serverAddress string) (*Client, error) {
	conn, err := grpc.Dial(
		serverAddress,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(10*1024*1024)),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to server: %w", err)
	}

	return &Client{
		conn:   conn,
		client: &grpcClient{conn: conn},
	}, nil
}

// Close закрывает клиентское соединение
func (c *Client) Close() error {
	return c.conn.Close()
}

// SetToken устанавливает токен аутентификации
func (c *Client) SetToken(token string) {
	c.token = token
}

// getContext возвращает контекст с токеном аутентификации
func (c *Client) getContext(ctx context.Context) context.Context {
	if c.token != "" {
		md := metadata.New(map[string]string{
			"authorization": c.token,
		})
		return metadata.NewOutgoingContext(ctx, md)
	}
	return ctx
}

// Методы аутентификации

// Register регистрирует нового пользователя
func (c *Client) Register(ctx context.Context, username, email, password string) (string, string, error) {
	req := &proto.RegisterRequest{
		Username: username,
		Email:    email,
		Password: password,
	}

	resp, err := c.client.Register(ctx, req)
	if err != nil {
		return "", "", fmt.Errorf("registration failed: %w", err)
	}

	return resp.UserId, resp.Token, nil
}

// Login аутентифицирует пользователя
func (c *Client) Login(ctx context.Context, username, password, otpCode string) (string, string, bool, error) {
	req := &proto.LoginRequest{
		Username: username,
		Password: password,
		OtpCode:  otpCode,
	}

	resp, err := c.client.Login(ctx, req)
	if err != nil {
		return "", "", false, fmt.Errorf("login failed: %w", err)
	}

	return resp.UserId, resp.Token, resp.RequiresOtp, nil
}

// Методы работы с данными

// CreateItem создает новый элемент данных
func (c *Client) CreateItem(ctx context.Context, item *proto.DataItem) (string, int64, time.Time, error) {
	ctx = c.getContext(ctx)

	req := &proto.CreateItemRequest{
		Item: item,
	}

	resp, err := c.client.CreateItem(ctx, req)
	if err != nil {
		return "", 0, time.Time{}, fmt.Errorf("failed to create item: %w", err)
	}

	createdAt := time.Time{}
	if resp.CreatedAt != nil {
		createdAt = *resp.CreatedAt
	}

	return resp.Id, resp.Version, createdAt, nil
}

// UpdateItem обновляет существующий элемент данных
func (c *Client) UpdateItem(ctx context.Context, item *proto.DataItem, clientVersion int64) (int64, time.Time, bool, *proto.DataItem, error) {
	ctx = c.getContext(ctx)

	req := &proto.UpdateItemRequest{
		Item:          item,
		ClientVersion: clientVersion,
	}

	resp, err := c.client.UpdateItem(ctx, req)
	if err != nil {
		return 0, time.Time{}, false, nil, fmt.Errorf("failed to update item: %w", err)
	}

	updatedAt := time.Time{}
	if resp.UpdatedAt != nil {
		updatedAt = *resp.UpdatedAt
	}

	return resp.Version, updatedAt, resp.Conflict, resp.ServerItem, nil
}

// DeleteItem удаляет элемент данных
func (c *Client) DeleteItem(ctx context.Context, itemID string, clientVersion int64) error {
	ctx = c.getContext(ctx)

	req := &proto.DeleteItemRequest{
		Id:            itemID,
		ClientVersion: clientVersion,
	}

	resp, err := c.client.DeleteItem(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to delete item: %w", err)
	}

	if !resp.Success {
		return fmt.Errorf("delete failed: %s", resp.Message)
	}

	return nil
}

// GetItem получает элемент данных
func (c *Client) GetItem(ctx context.Context, itemID string) (*proto.DataItem, error) {
	ctx = c.getContext(ctx)

	req := &proto.GetItemRequest{
		Id: itemID,
	}

	resp, err := c.client.GetItem(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get item: %w", err)
	}

	return resp.Item, nil
}

// ListItems получает все элементы данных
func (c *Client) ListItems(ctx context.Context, itemType proto.ItemType) ([]*proto.DataItem, error) {
	ctx = c.getContext(ctx)

	req := &proto.ListItemsRequest{
		Type: itemType,
	}

	resp, err := c.client.ListItems(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to list items: %w", err)
	}

	return resp.Items, nil
}

// SyncData синхронизирует данные с сервером
func (c *Client) SyncData(ctx context.Context, lastSyncTime time.Time, clientItems []*proto.DataItem) ([]*proto.DataItem, time.Time, []string, error) {
	ctx = c.getContext(ctx)

	req := &proto.SyncDataRequest{
		LastSyncTime: &lastSyncTime,
		ClientItems:  clientItems,
	}

	resp, err := c.client.SyncData(ctx, req)
	if err != nil {
		return nil, time.Time{}, nil, fmt.Errorf("sync failed: %w", err)
	}

	syncTime := time.Now()
	if resp.SyncTime != nil {
		syncTime = *resp.SyncTime
	}

	return resp.ServerItems, syncTime, resp.Conflicts, nil
}

// grpcClient - простая обертка, реализующая интерфейс proto.GophKeeperClient
type grpcClient struct {
	conn *grpc.ClientConn
}

func (g *grpcClient) Register(ctx context.Context, req *proto.RegisterRequest) (*proto.RegisterResponse, error) {
	return nil, fmt.Errorf("not implemented: use protoc-generated code")
}

func (g *grpcClient) Login(ctx context.Context, req *proto.LoginRequest) (*proto.LoginResponse, error) {
	return nil, fmt.Errorf("not implemented: use protoc-generated code")
}

func (g *grpcClient) CreateItem(ctx context.Context, req *proto.CreateItemRequest) (*proto.CreateItemResponse, error) {
	return nil, fmt.Errorf("not implemented: use protoc-generated code")
}

func (g *grpcClient) UpdateItem(ctx context.Context, req *proto.UpdateItemRequest) (*proto.UpdateItemResponse, error) {
	return nil, fmt.Errorf("not implemented: use protoc-generated code")
}

func (g *grpcClient) DeleteItem(ctx context.Context, req *proto.DeleteItemRequest) (*proto.DeleteItemResponse, error) {
	return nil, fmt.Errorf("not implemented: use protoc-generated code")
}

func (g *grpcClient) GetItem(ctx context.Context, req *proto.GetItemRequest) (*proto.GetItemResponse, error) {
	return nil, fmt.Errorf("not implemented: use protoc-generated code")
}

func (g *grpcClient) ListItems(ctx context.Context, req *proto.ListItemsRequest) (*proto.ListItemsResponse, error) {
	return nil, fmt.Errorf("not implemented: use protoc-generated code")
}

func (g *grpcClient) SyncData(ctx context.Context, req *proto.SyncDataRequest) (*proto.SyncDataResponse, error) {
	return nil, fmt.Errorf("not implemented: use protoc-generated code")
}
