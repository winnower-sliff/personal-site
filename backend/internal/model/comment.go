package model

type Comment struct {
	Model
	TargetType string `gorm:"size:20;index:idx_comment_target" json:"targetType"`
	TargetID   uint   `gorm:"index:idx_comment_target" json:"targetId"`
	ParentID   *uint  `gorm:"index" json:"parentId"`
	Nickname   string `gorm:"size:50" json:"nickname"`
	Email      string `gorm:"size:100" json:"email"`
	Content    string `gorm:"type:text;not null" json:"content"`
	Status     string `gorm:"size:20;index;default:pending" json:"status"`
	IP         string `gorm:"size:50" json:"ip"`
}
