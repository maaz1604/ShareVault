package handlers

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"sharevault/models"
	"sharevault/repositories"
	"sharevault/services"
	"sharevault/utils"
	"strconv"
	"strings"
)

func (a API) Upload(c *gin.Context) {
	r := c.Request
	limit := a.Config.Limit
	r.Body = http.MaxBytesReader(c.Writer, r.Body, limit+(64<<10))
	reader, err := r.MultipartReader()
	if err != nil {
		utils.Fail(c, 400, "Expected multipart upload")
		return
	}
	part, err := reader.NextPart()
	if err != nil || part.FormName() != "file" {
		utils.Fail(c, 400, "Expected file field")
		return
	}
	_, params, _ := mime.ParseMediaType(part.Header.Get("Content-Disposition"))
	name := params["filename"]
	stored := services.Token()
	path := filepath.Join(a.Config.Dir, stored)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if !check(c, err) {
		return
	}
	saved := false
	defer func() {
		f.Close()
		if !saved {
			os.Remove(path)
		}
	}()
	size, err := io.Copy(f, io.LimitReader(part, limit+1))
	if size > limit {
		utils.Fail(c, 413, "File exceeds upload limit")
		return
	}
	if err != nil {
		utils.Fail(c, 400, "Incomplete upload")
		return
	}
	kind := services.Validate(name, f, size)
	if kind == "" {
		utils.Fail(c, 400, "Invalid name, empty file or unsupported content")
		return
	}
	if !check(c, f.Close()) {
		return
	}
	file := models.File{OriginalName: name, StoredName: stored, UserID: c.GetUint("user"), MimeType: kind, Size: size}
	saved = check(c, a.DB.Create(&file).Error)
	if saved {
		c.JSON(201, file)
	}
}
func (a API) List(c *gin.Context) {
	q := repositories.Owned(a.DB, c.GetUint("user"))
	if name := c.Query("q"); name != "" {
		q = q.Where("strpos(lower(original_name),lower(?))>0", name)
	}
	if ext := c.Query("type"); ext != "" {
		q = q.Where("lower(split_part(original_name,'.',-1))=?", strings.ToLower(ext))
	}
	var files []models.File
	if check(c, q.Order("id desc").Find(&files).Error) {
		c.JSON(200, files)
	}
}
func (a API) Owner(fn func(*gin.Context, models.File)) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseUint(c.Param("id"), 10, 63)
		if err != nil || id == 0 {
			utils.Fail(c, 400, "Invalid file ID")
			return
		}
		var f models.File
		if check(c, repositories.Owned(a.DB, c.GetUint("user")).First(&f, id).Error) {
			fn(c, f)
		}
	}
}
func (a API) Detail(c *gin.Context, f models.File) { c.JSON(200, f) }
func (a API) Delete(c *gin.Context, f models.File) {
	if !check(c, a.DB.Delete(&f).Error) {
		return
	}
	if err := os.Remove(filepath.Join(a.Config.Dir, f.StoredName)); err != nil {
		log.Printf("Storage cleanup failed for file %d: %v", f.ID, err)
	}
	c.Status(204)
}
func (a API) Download(c *gin.Context, f models.File) {
	src, err := os.Open(filepath.Join(a.Config.Dir, f.StoredName))
	if !check(c, err) {
		return
	}
	defer src.Close()
	c.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": f.OriginalName}))
	c.Header("Content-Length", strconv.FormatInt(f.Size, 10))
	c.Header("Content-Type", "application/octet-stream")
	if services.Stream(c.Writer, src, f.Size) {
		if err := a.DB.Model(&f).UpdateColumn("download_count", gorm.Expr("download_count + 1")).Error; err != nil {
			log.Print(err)
		}
	}
}
func (a API) Stats(c *gin.Context) {
	s, err := repositories.Totals(a.DB, c.GetUint("user"))
	if check(c, err) {
		c.JSON(200, s)
	}
}
