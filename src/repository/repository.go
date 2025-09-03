package repository

import (
	"userauth/utils/database"
)

type PgSQLRepository struct{}

var IPgSQLRepo ISQLRepository

func PgSQLInit() {
	IPgSQLRepo = &PgSQLRepository{}
}


func (r *PgSQLRepository) Insert(req interface{}) error {
	if err := database.PgSQLDB.Debug().Create(req).Error; err != nil {
		return err
	}
	return nil
}

func (r *PgSQLRepository) FindOneWhere(out interface{}, query string, args ...interface{}) error {
	return database.PgSQLDB.Debug().Where(query, args...).First(out).Error
}
