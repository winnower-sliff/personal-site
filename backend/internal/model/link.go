package model

type Link struct {
	Model
	Name        string `gorm:"size:50;not null" json:"name"`
	URL         string `gorm:"size:255;not null" json:"url"`
	Description string `gorm:"size:255" json:"description"`
	Logo        string `gorm:"size:255" json:"logo"`
	Sort        int    `gorm:"default:0" json:"sort"`
	Status      int8   `gorm:"default:1" json:"status"`
}
