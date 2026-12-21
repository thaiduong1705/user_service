package domain

import "github.com/thaiduong1705/common_pkgs/dbutil"

// User is an account stored in the database.
type User struct {
	dbutil.Base
	Username    string `gorm:"unique;not null"`
	Password    string `gorm:"not null"`
	DisplayName string
	Email       string `gorm:"unique;not null"`
}
