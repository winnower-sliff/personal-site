package model

type Category struct {
	Model
	Name        string `gorm:"uniqueIndex;size:50;not null" json:"name"`
	Slug        string `gorm:"uniqueIndex;size:50;not null" json:"slug"`
	Description string `gorm:"size:255" json:"description"`
	Sort        int    `gorm:"default:0" json:"sort"`
}
