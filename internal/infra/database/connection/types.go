package connection

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"gorm.io/gorm"
)

type IConnection interface {
	Disconnect() error
	Ping() error
}

type IGormConnection interface {
	IConnection
	GetConnection() *gorm.DB
}

type IPgxConnection interface {
	IConnection
	GetConnection() *pgxpool.Pool
}
