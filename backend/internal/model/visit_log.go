package model

import "time"

type VisitLog struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Path      string    `gorm:"size:255;index" json:"path"`
	IP        string    `gorm:"size:50;index" json:"ip"`
	UserAgent string    `gorm:"size:500" json:"userAgent"`
	Referer   string    `gorm:"size:500" json:"referer"`
	CreatedAt time.Time `gorm:"index" json:"createdAt"`
}
