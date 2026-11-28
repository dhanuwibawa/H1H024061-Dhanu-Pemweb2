package model

import "time"

type MataKuliah struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Kode      string    `gorm:"size:20;uniqueIndex;not null" json:"kode"`
	Nama      string    `gorm:"size:100;not null" json:"nama"`
	SKS       int       `gorm:"not null" json:"sks"`
	Semester  int       `gorm:"not null" json:"semester"`
	CreatedAt time.Time `json:"dibuat_pada"`
	UpdatedAt time.Time `json:"diubah_pada"`
}

// Menentukan nama tabel pada MySQL
func (MataKuliah) TableName() string {
	return "mata_kuliah"
}
