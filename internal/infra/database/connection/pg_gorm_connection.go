package connection

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type PGGormConnection struct {
	db *gorm.DB
}

func NewPGGormConnection(dsn string) (*PGGormConnection, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	return &PGGormConnection{db: db}, nil
}

func (c *PGGormConnection) Disconnect() error {
	db, err := c.db.DB()
	if err != nil {
		return err
	}
	if db == nil {
		return nil
	}
	return db.Close()
}

func (c *PGGormConnection) Ping() error {
	db, err := c.db.DB()
	if err != nil {
		return err
	}
	return db.Ping()
}
