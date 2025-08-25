// internal/models/todo.go
package models

import "gorm.io/gorm"

type Todo struct {
	gorm.Model
	Title       string `gorm:"size:255;not null" json:"title" binding:"required"`
	Description string `gorm:"type:text" json:"description"`
	Completed   bool   `gorm:"default:false" json:"completed"`
	UserID      uint   `gorm:"not null" json:"user_id"` // 外键，关联用户
	User        User   // 属于用户
}
