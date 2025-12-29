package domain

import "time"


type User struct {
	ID       uint      `json:"id" gorm:"primaryKey,autoIncrement"`
	Name     string    `json:"name" gorm:"not null"`
	Lastname string    `json:"lastname" gorm:"not null"`
	Birthday time.Time `json:"birthday" gorm:"type:date"`
}