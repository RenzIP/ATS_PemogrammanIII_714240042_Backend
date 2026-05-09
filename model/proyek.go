package model

import "time"

const (
	ProjectStatusDraft     = "draft"
	ProjectStatusOngoing   = "ongoing"
	ProjectStatusCompleted = "completed"
	ProjectStatusCancelled = "cancelled"
)

type Proyek struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	Judul        string     `gorm:"column:judul;size:255;not null" json:"judul"`
	Deskripsi    string     `gorm:"column:deskripsi;type:text" json:"deskripsi"`
	KlienID      uint       `gorm:"column:klien_id;not null;index" json:"klien_id"`
	FreelancerID *uint      `gorm:"column:freelancer_id;index" json:"freelancer_id"`
	Budget       int64      `gorm:"column:budget;not null;default:0;check:budget >= 0" json:"budget"`
	Status       string     `gorm:"column:status;size:32;not null;default:draft" json:"status"`
	StartedAt    *time.Time `gorm:"column:started_at" json:"started_at"`
	EndedAt      *time.Time `gorm:"column:ended_at" json:"ended_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`

	Klien      Klien        `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"klien,omitempty"`
	Freelancer *Freelancer  `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"freelancer,omitempty"`
	Pembayaran []Pembayaran `gorm:"foreignKey:ProyekID" json:"pembayaran,omitempty"`
}

func (Proyek) TableName() string {
	return "proyek"
}
