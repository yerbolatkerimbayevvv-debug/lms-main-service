package model

import "time"

type Chapter struct {
	ID          uint   `gorm:"primaryKey"`
	Name        string `gorm:"type:varchar(255);not null"`
	Description string `gorm:"type:text"`
	Order       int    `gorm:"column:order;not null"`
	CourseID    uint   `gorm:"not null;index"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
