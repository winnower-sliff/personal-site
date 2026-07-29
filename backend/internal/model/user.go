package model

type User struct {
	Model
	Username     string `gorm:"uniqueIndex;size:50;not null" json:"username"`
	PasswordHash string `gorm:"size:255;not null" json:"-"`
	Nickname     string `gorm:"size:50" json:"nickname"`
	Email        string `gorm:"size:100" json:"email"`
	Role         string `gorm:"size:20;default:admin" json:"role"`
	Status       int8   `gorm:"default:1" json:"status"`
}
