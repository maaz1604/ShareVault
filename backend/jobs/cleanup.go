package jobs

import (
	"context"
	"gorm.io/gorm"
	"log"
	"sharevault/models"
	"time"
)

func Clean(ctx context.Context, db *gorm.DB) error {
	return db.WithContext(ctx).Where("expires_at <= NOW()").Delete(&models.ShareLink{}).Error
}
func Run(ctx context.Context, db *gorm.DB) {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := Clean(ctx, db); err != nil {
				log.Print(err)
			}
		}
	}
}
