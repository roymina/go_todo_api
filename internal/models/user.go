package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Username string `gorm:"size:255;not null;unique" json:"username" binding:"required"`
	Password string `gorm:"size:255;not null" json:"password" binding:"required"`
	Todos    []Todo // 用户拥有的所有待办事项
}
