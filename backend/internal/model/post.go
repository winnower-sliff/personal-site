package model

import "time"

type Post struct {
	Model
	Title       string     `gorm:"size:200;not null" json:"title"`
	Slug        string     `gorm:"uniqueIndex;size:200" json:"slug"`
	Summary     string     `gorm:"size:500" json:"summary"`
	Content     string     `gorm:"type:longtext" json:"content"`
	Cover       string     `gorm:"size:500" json:"cover"`
	CategoryID  *uint      `gorm:"index" json:"categoryId"`
	Category    *Category  `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Tags        []Tag      `gorm:"many2many:post_tags;" json:"tags,omitempty"`
	Status      string     `gorm:"size:20;index;default:draft" json:"status"`
	IsTop       bool       `gorm:"default:false" json:"isTop"`
	Views       int        `gorm:"default:0" json:"views"`
	PublishedAt *time.Time `gorm:"index" json:"publishedAt"`
}
