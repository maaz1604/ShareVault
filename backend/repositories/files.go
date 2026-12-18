package repositories

import (
	"gorm.io/gorm"
	"sharevault/models"
)

func Owned(db *gorm.DB, user uint) *gorm.DB {
	return db.Model(&models.File{}).Where("user_id = ?", user).Preload("Link", "expires_at > NOW()")
}

type Stats struct {
	Files     int64 `json:"files"`
	Storage   int64 `json:"storage"`
	Downloads int64 `json:"downloads"`
	Links     int64 `json:"links"`
}

func Totals(db *gorm.DB, user uint) (Stats, error) {
	var s Stats
	err := db.Raw(`SELECT count(*) AS files, coalesce(sum(size),0) AS storage,
 coalesce(sum(download_count),0) AS downloads, count(l.id) AS links
 FROM files f LEFT JOIN share_links l ON l.file_id=f.id AND l.expires_at>NOW()
 WHERE f.user_id=?`, user).Scan(&s).Error
	return s, err
}
