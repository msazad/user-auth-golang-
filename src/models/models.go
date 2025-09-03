package models

import (
	"time"
	db "userauth/utils/database"
)

type User struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Email    string `gorm:"uniqueIndex;type:varchar(255)" json:"email"`
	Password string `gorm:"type:varchar(255)" json:"-"`
	Name     string `gorm:"type:varchar(255)" json:"name"`
	CreatedAt time.Time
}

func UserMigrate() {
	db.PgSQLDB.AutoMigrate(&User{})
}
