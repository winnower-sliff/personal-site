package model

type Project struct {
	Model
	Name        string `gorm:"size:100;not null" json:"name"`
	Description string `gorm:"type:text" json:"description"`
	Cover       string `gorm:"size:500" json:"cover"`
	TechStack   string `gorm:"size:500" json:"techStack"`
	DemoURL     string `gorm:"column:demo_url;size:500" json:"demoUrl"`
	RepoURL     string `gorm:"column:repo_url;size:500" json:"repoUrl"`
	Sort        int    `gorm:"default:0" json:"sort"`
}
