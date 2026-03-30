package model

import "time"

type SharedFile struct {
	ID            uint      `gorm:"primarykey" json:"id"`
	OriginalName  string    `gorm:"not null" json:"original_name"`
	StoredName    string    `gorm:"not null" json:"stored_name"`
	Code          string    `gorm:"uniqueIndex;not null" json:"code"`
	Password      string    `gorm:"not null" json:"password"`
	FileSize      int64     `gorm:"not null" json:"file_size"`
	FilePath      string    `gorm:"not null" json:"-"`
	DownloadCount int       `gorm:"default:0" json:"download_count"`
	CreatedAt     time.Time `json:"created_at"`
}
