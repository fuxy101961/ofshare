package main

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/ofshare/ofshare/internal/config"
	"github.com/ofshare/ofshare/internal/handler"
	"github.com/ofshare/ofshare/internal/middleware"
	"github.com/ofshare/ofshare/internal/store"
)

//go:embed templates/*
var templateFS embed.FS

//go:embed static/*
var staticFS embed.FS

func main() {
	cfgPath := "config.yaml"
	if len(os.Args) > 1 {
		cfgPath = os.Args[1]
	}

	if err := config.Load(cfgPath); err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	if err := os.MkdirAll(config.C.Storage.UploadDir, 0755); err != nil {
		log.Fatalf("创建上传目录失败: %v", err)
	}

	if err := store.Init(); err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	tmpl := template.New("")
	fs.WalkDir(templateFS, "templates", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".html") {
			return err
		}
		data, _ := templateFS.ReadFile(path)
		name := strings.TrimPrefix(path, "templates/")
		name = filepath.ToSlash(name)
		template.Must(tmpl.New(name).Parse(string(data)))
		return nil
	})
	r.SetHTMLTemplate(tmpl)

	r.Use(middleware.AdminGuard())

	r.StaticFS("/static", http.FS(staticFS))

	r.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/admin/login")
	})

	r.GET("/admin/login", func(c *gin.Context) {
		c.HTML(http.StatusOK, "admin/login.html", nil)
	})
	r.GET("/admin", func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/admin/dashboard")
	})
	r.GET("/admin/dashboard", func(c *gin.Context) {
		c.HTML(http.StatusOK, "admin/dashboard.html", nil)
	})

	r.POST("/api/login", handler.Login)

	api := r.Group("/api", middleware.JWTAuth())
	{
		api.POST("/upload", handler.Upload)
		api.GET("/files", handler.ListFiles)
		api.PUT("/files/:id", handler.ReuploadFile)
		api.DELETE("/files/:id", handler.DeleteFile)
	}

	r.GET("/ofs/:code", handler.SharePage)
	r.POST("/ofs/:code/verify", handler.VerifyPassword)

	r.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/admin") {
			c.Redirect(http.StatusFound, "/admin/dashboard")
			return
		}
		c.String(http.StatusNotFound, "404 Not Found")
	})

	addr := fmt.Sprintf("%s:%d", config.C.Server.Host, config.C.Server.Port)
	log.Printf("ofshare 启动于 %s", addr)
	log.Printf("管理后台: %s/admin/login", config.C.Server.BaseURL)
	if err := r.Run(addr); err != nil {
		log.Fatalf("启动失败: %v", err)
	}
}
