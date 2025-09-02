package repository

import (
	"github.com/sandronister/api-gin-go/internal/infra/database/connection"
	"gorm.io/gorm"
)

type abstractRepo struct {
	db *gorm.DB
}

func newAbstractRepo(connection connection.IGormConnection) *abstractRepo {
	db := connection.GetConnection()
	return &abstractRepo{db: db}
}

func (r *abstractRepo) Create(value interface{}) error {
	return r.db.Create(value).Error
}

func (r *abstractRepo) Delete(value interface{}, conds ...interface{}) error {
	return r.db.Delete(value, conds...).Error
}

func (r *abstractRepo) Find(out interface{}, where ...interface{}) error {
	return r.db.Find(out, where...).Error
}

func (r *abstractRepo) Update(value interface{}) error {
	return r.db.Model(value).UpdateColumns(value).Error
}
