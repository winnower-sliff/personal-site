package model

type Comment struct {
	Model
	PostID   uint  `gorm:"index;not null" json:"postId"`
	Post     *Post `gorm:"foreignKey:PostID" json:"post,omitempty"`
	ParentID *uint `gorm:"index" json:"parentId"`
	Nickname string `gorm:"size:50" json:"nickname"`
	Email    string `gorm:"size:100" json:"email"`
	Content  string `gorm:"type:text;not null" json:"content"`
	IP       string `gorm:"size:50" json:"ip"`
}
