package handler

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/ofshare/ofshare/internal/config"
	"github.com/ofshare/ofshare/internal/model"
	"github.com/ofshare/ofshare/internal/store"
	"github.com/ofshare/ofshare/internal/utils"
)

func Login(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	if req.Username != config.C.Admin.Username || req.Password != config.C.Admin.Password {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码错误"})
		return
	}

	token, err := utils.GenerateJWT(req.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成token失败"})
		return
	}

	c.SetCookie("token", token, config.C.JWT.ExpireHours*3600, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"token": token})
}

func Upload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择文件"})
		return
	}

	if file.Size > config.C.Storage.MaxFileSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("文件大小超过限制 (%s)", utils.FormatFileSize(config.C.Storage.MaxFileSize))})
		return
	}

	customPwd := c.PostForm("password")

	code := utils.RandomCode(6)
	password := customPwd
	if password == "" {
		password = utils.RandomPassword(8)
	}
	storedName := uuid.New().String() + filepath.Ext(file.Filename)

	if err := os.MkdirAll(config.C.Storage.UploadDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建存储目录失败"})
		return
	}

	filePath := filepath.Join(config.C.Storage.UploadDir, storedName)
	if err := c.SaveUploadedFile(file, filePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存文件失败"})
		return
	}

	sf := model.SharedFile{
		OriginalName: file.Filename,
		StoredName:   storedName,
		Code:         code,
		Password:     password,
		FileSize:     file.Size,
		FilePath:     filePath,
	}
	if err := store.DB.Create(&sf).Error; err != nil {
		os.Remove(filePath)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存记录失败"})
		return
	}

	baseURL := config.C.Server.BaseURL
	c.JSON(http.StatusOK, gin.H{
		"id":            sf.ID,
		"original_name": sf.OriginalName,
		"code":          sf.Code,
		"password":      sf.Password,
		"file_size":     utils.FormatFileSize(sf.FileSize),
		"access_url":    fmt.Sprintf("%s/ofs/%s", baseURL, sf.Code),
		"download_url":  fmt.Sprintf("%s/ofs/%s?pwd=%s", baseURL, sf.Code, sf.Password),
	})
}

func ListFiles(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}

	var total int64
	store.DB.Model(&model.SharedFile{}).Count(&total)

	var files []model.SharedFile
	store.DB.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&files)

	baseURL := config.C.Server.BaseURL
	type fileItem struct {
		model.SharedFile
		FileSizeStr string `json:"file_size_str"`
		AccessURL   string `json:"access_url"`
		DownloadURL string `json:"download_url"`
	}

	items := make([]fileItem, len(files))
	for i, f := range files {
		items[i] = fileItem{
			SharedFile:  f,
			FileSizeStr: utils.FormatFileSize(f.FileSize),
			AccessURL:   fmt.Sprintf("%s/ofs/%s", baseURL, f.Code),
			DownloadURL: fmt.Sprintf("%s/ofs/%s?pwd=%s", baseURL, f.Code, f.Password),
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"total": total,
		"page":  page,
		"size":  size,
		"files": items,
	})
}

func DeleteFile(c *gin.Context) {
	id := c.Param("id")
	var sf model.SharedFile
	if err := store.DB.First(&sf, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "文件不存在"})
		return
	}

	os.Remove(sf.FilePath)

	store.DB.Delete(&sf)
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

func ReuploadFile(c *gin.Context) {
	id := c.Param("id")
	var sf model.SharedFile
	if err := store.DB.First(&sf, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "文件不存在"})
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择文件"})
		return
	}

	if file.Size > config.C.Storage.MaxFileSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("文件大小超过限制 (%s)", utils.FormatFileSize(config.C.Storage.MaxFileSize))})
		return
	}

	storedName := uuid.New().String() + filepath.Ext(file.Filename)
	newPath := filepath.Join(config.C.Storage.UploadDir, storedName)
	if err := c.SaveUploadedFile(file, newPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存文件失败"})
		return
	}

	oldPath := sf.FilePath
	sf.OriginalName = file.Filename
	sf.StoredName = storedName
	sf.FileSize = file.Size
	sf.FilePath = newPath

	if err := store.DB.Save(&sf).Error; err != nil {
		os.Remove(newPath)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新记录失败"})
		return
	}

	os.Remove(oldPath)

	baseURL := config.C.Server.BaseURL
	c.JSON(http.StatusOK, gin.H{
		"id":            sf.ID,
		"original_name": sf.OriginalName,
		"code":          sf.Code,
		"password":      sf.Password,
		"file_size":     utils.FormatFileSize(sf.FileSize),
		"access_url":    fmt.Sprintf("%s/ofs/%s", baseURL, sf.Code),
		"download_url":  fmt.Sprintf("%s/ofs/%s?pwd=%s", baseURL, sf.Code, sf.Password),
	})
}
