package model

import (
	"time"

	"gorm.io/datatypes"
)

const (
	PaymentStatusPending   = "pending"
	PaymentStatusCompleted = "completed"
	PaymentStatusFailed    = "failed"
	PaymentStatusRefunded  = "refunded"
)

type Pembayaran struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	ProyekID     uint           `gorm:"column:proyek_id;not null;index" json:"proyek_id"`
	FreelancerID uint           `gorm:"column:freelancer_id;not null;index" json:"freelancer_id"`
	Jumlah       int64          `gorm:"column:jumlah;not null;check:jumlah >= 0" json:"jumlah"`
	Status       string         `gorm:"column:status;size:32;not null" json:"status"`
	Metadata     datatypes.JSON `gorm:"column:metadata;type:jsonb" json:"metadata,omitempty"`
	PaidAt       *time.Time     `gorm:"column:paid_at" json:"paid_at"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`

	Proyek     Proyek     `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"proyek,omitempty"`
	Freelancer Freelancer `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"freelancer,omitempty"`
}

func (Pembayaran) TableName() string {
	return "pembayaran"
}
