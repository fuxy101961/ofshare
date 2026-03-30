package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ofshare/ofshare/internal/model"
	"github.com/ofshare/ofshare/internal/store"
	"github.com/ofshare/ofshare/internal/utils"
)

func SharePage(c *gin.Context) {
	code := c.Param("code")

	var sf model.SharedFile
	if err := store.DB.Where("code = ?", code).First(&sf).Error; err != nil {
		c.HTML(http.StatusNotFound, "share/password.html", gin.H{
			"Error": "分享链接不存在或已失效",
			"Code":  code,
		})
		return
	}

	pwd := c.Query("pwd")
	if pwd != "" {
		if pwd == sf.Password {
			store.DB.Model(&sf).UpdateColumn("download_count", sf.DownloadCount+1)
			c.Header("Content-Disposition", "attachment; filename=\""+sf.OriginalName+"\"")
			c.File(sf.FilePath)
			return
		}
		c.HTML(http.StatusOK, "share/password.html", gin.H{
			"Error": "密码错误",
			"Code":  code,
		})
		return
	}

	c.HTML(http.StatusOK, "share/password.html", gin.H{
		"Code": code,
	})
}

func VerifyPassword(c *gin.Context) {
	code := c.Param("code")
	var req struct {
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入密码"})
		return
	}

	var sf model.SharedFile
	if err := store.DB.Where("code = ?", code).First(&sf).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "分享链接不存在"})
		return
	}

	if req.Password != sf.Password {
		c.JSON(http.StatusForbidden, gin.H{"error": "密码错误"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"filename":  sf.OriginalName,
		"file_size": utils.FormatFileSize(sf.FileSize),
		"code":      sf.Code,
		"password":  sf.Password,
	})
}

func DownloadFile(c *gin.Context) {
	code := c.Param("code")
	pwd := c.Query("pwd")

	var sf model.SharedFile
	if err := store.DB.Where("code = ?", code).First(&sf).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "分享链接不存在"})
		return
	}

	if pwd != sf.Password {
		c.JSON(http.StatusForbidden, gin.H{"error": "密码错误"})
		return
	}

	store.DB.Model(&sf).UpdateColumn("download_count", sf.DownloadCount+1)
	c.Header("Content-Disposition", "attachment; filename=\""+sf.OriginalName+"\"")
	c.File(sf.FilePath)
}
