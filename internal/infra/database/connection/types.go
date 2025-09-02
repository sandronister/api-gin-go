package connection

import "gorm.io/gorm"

type IConnection interface {
	Disconnect() error
	Ping() error
}

type IGormConnection interface {
	IConnection
	GetConnection() *gorm.DB
}
