package connection

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PGConnection struct {
	db *pgxpool.Pool
}

func NewPGConnection(db *pgxpool.Pool) *PGConnection {
	return &PGConnection{db: db}
}

func (c *PGConnection) Disconnect() error {
	c.db.Close()
	return nil
}

func (c *PGConnection) Ping() error {
	return c.db.Ping(context.Background())
}

func (c *PGConnection) GetConnection() interface{} {
	return c.db
}
