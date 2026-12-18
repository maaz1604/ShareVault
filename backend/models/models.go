package models

import "time"

type User struct {
	ID           uint      `json:"id"`
	Name         string    `gorm:"not null" json:"name"`
	Email        string    `gorm:"uniqueIndex;not null" json:"email"`
	PasswordHash string    `gorm:"not null" json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
type File struct {
	ID            uint       `json:"id"`
	UserID        uint       `gorm:"index;not null" json:"-"`
	User          User       `json:"-"`
	OriginalName  string     `gorm:"not null" json:"original_name"`
	StoredName    string     `gorm:"uniqueIndex;not null" json:"-"`
	MimeType      string     `gorm:"not null" json:"mime_type"`
	Size          int64      `gorm:"not null" json:"size"`
	DownloadCount int64      `gorm:"default:0;not null" json:"download_count"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	Link          *ShareLink `gorm:"constraint:OnDelete:CASCADE;" json:"link"`
}
type ShareLink struct {
	ID        uint      `json:"-"`
	FileID    uint      `gorm:"uniqueIndex;not null" json:"-"`
	Token     string    `gorm:"uniqueIndex;not null" json:"token"`
	ExpiresAt time.Time `gorm:"index;not null" json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}
