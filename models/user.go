package models

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name     string `gorm:"type:varchar(100)" json:"name"`
	Email    string `gorm:"type:varchar(100);uniqueIndex" json:"email"`
	Password string `gorm:"type:varchar(255)" json:"-"` // Json "-" agar password tidak return di API
	Role     string `gorm:"type:varchar(20);default:'staff'" json:"role"`
}
