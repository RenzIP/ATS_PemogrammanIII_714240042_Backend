package model

import "time"

type Freelancer struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Nama        string    `gorm:"column:nama;size:255;not null" json:"nama"`
	Email       string    `gorm:"column:email;size:255;not null;uniqueIndex" json:"email"`
	Telepon     string    `gorm:"column:telepon;size:50" json:"telepon"`
	Skill       string    `gorm:"column:skill;size:255" json:"skill"`
	RatePerHour int64     `gorm:"column:rate_per_hour;not null;default:0;check:rate_per_hour >= 0" json:"rate_per_hour"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Proyek     []Proyek     `gorm:"foreignKey:FreelancerID" json:"proyek,omitempty"`
	Pembayaran []Pembayaran `gorm:"foreignKey:FreelancerID" json:"pembayaran,omitempty"`
}
