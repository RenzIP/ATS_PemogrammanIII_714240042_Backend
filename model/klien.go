package model

import "time"

type Klien struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Nama      string    `gorm:"column:nama;size:255;not null" json:"nama"`
	Email     string    `gorm:"column:email;size:255;not null;uniqueIndex" json:"email"`
	Telepon   string    `gorm:"column:telepon;size:50" json:"telepon"`
	Alamat    string    `gorm:"column:alamat;type:text" json:"alamat"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Proyek []Proyek `gorm:"foreignKey:KlienID" json:"proyek,omitempty"`
}

func (Klien) TableName() string {
	return "klien"
}
