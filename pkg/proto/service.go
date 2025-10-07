// Package proto определяет интерфейс gRPC сервиса для GophKeeper.
package proto

import (
	"context"
)

// GophKeeperServer - серверный API для сервиса GophKeeper.
type GophKeeperServer interface {
	Register(context.Context, *RegisterRequest) (*RegisterResponse, error)
	Login(context.Context, *LoginRequest) (*LoginResponse, error)

	CreateItem(context.Context, *CreateItemRequest) (*CreateItemResponse, error)
	UpdateItem(context.Context, *UpdateItemRequest) (*UpdateItemResponse, error)
	DeleteItem(context.Context, *DeleteItemRequest) (*DeleteItemResponse, error)
	GetItem(context.Context, *GetItemRequest) (*GetItemResponse, error)
	ListItems(context.Context, *ListItemsRequest) (*ListItemsResponse, error)

	SyncData(context.Context, *SyncDataRequest) (*SyncDataResponse, error)
}

// GophKeeperClient - клиентский API для сервиса GophKeeper.
type GophKeeperClient interface {
	Register(ctx context.Context, req *RegisterRequest) (*RegisterResponse, error)
	Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error)

	CreateItem(ctx context.Context, req *CreateItemRequest) (*CreateItemResponse, error)
	UpdateItem(ctx context.Context, req *UpdateItemRequest) (*UpdateItemResponse, error)
	DeleteItem(ctx context.Context, req *DeleteItemRequest) (*DeleteItemResponse, error)
	GetItem(ctx context.Context, req *GetItemRequest) (*GetItemResponse, error)
	ListItems(ctx context.Context, req *ListItemsRequest) (*ListItemsResponse, error)

	SyncData(ctx context.Context, req *SyncDataRequest) (*SyncDataResponse, error)
}
