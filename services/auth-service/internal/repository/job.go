package repository

import "time"

type Job struct {
	ID             string `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	CompanyID      string `gorm:"type:uuid"`
	Title          string
	Description    string
	Location       string
	EmploymentType string
	SalaryMin      int
	SalaryMax      int
	PostedBy       string `gorm:"type:uuid"`
	IsActive       bool   `gorm:"default:true"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
