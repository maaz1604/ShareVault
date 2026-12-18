package handlers

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"
	"sharevault/models"
	"sharevault/services"
	"sharevault/utils"
	"time"
)

func (a API) Share(c *gin.Context, f models.File) {
	var input struct {
		Hours int `binding:"oneof=1 24 168"`
	}
	if !utils.Bind(c, &input) {
		return
	}
	link := models.ShareLink{FileID: f.ID, Token: services.Token(), ExpiresAt: time.Now().Add(time.Duration(input.Hours) * time.Hour)}
	err := a.DB.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "file_id"}}, DoUpdates: clause.AssignmentColumns([]string{"token", "expires_at", "created_at"})}).Create(&link).Error
	if check(c, err) {
		c.JSON(201, link)
	}
}
func (a API) Link(c *gin.Context, f models.File) {
	if f.Link == nil {
		utils.Fail(c, 404, "No active link")
		return
	}
	c.JSON(200, f.Link)
}
func (a API) Revoke(c *gin.Context, f models.File) {
	if check(c, a.DB.Where("file_id=?", f.ID).Delete(&models.ShareLink{}).Error) {
		c.Status(204)
	}
}
func (a API) Public(download bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var link models.ShareLink
		if !check(c, a.DB.Where("token=?", c.Param("token")).First(&link).Error) {
			return
		}
		if !link.ExpiresAt.After(time.Now()) {
			utils.Fail(c, 410, "This link has expired")
			return
		}
		var f models.File
		if !check(c, a.DB.First(&f, link.FileID).Error) {
			return
		}
		if download {
			a.Download(c, f)
			return
		}
		c.JSON(200, gin.H{"original_name": f.OriginalName, "size": f.Size, "expires_at": link.ExpiresAt})
	}
}
