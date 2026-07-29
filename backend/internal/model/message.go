package model

type Message struct {
	Model
	Name    string `gorm:"size:50;not null" json:"name"`
	Email   string `gorm:"size:100" json:"email"`
	Content string `gorm:"type:text;not null" json:"content"`
	IP      string `gorm:"size:50" json:"ip"`
	IsRead  bool   `gorm:"default:false" json:"isRead"`
}
