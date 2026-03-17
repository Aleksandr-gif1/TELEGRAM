package handlers

import (
	"fmt"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

// UploadHandler обработчик для загрузки файлов
type UploadHandler struct {
	uploadDir string
}

func NewUploadHandler(uploadDir string) *UploadHandler {
	return &UploadHandler{uploadDir: uploadDir}
}

// UploadFile godoc
// @Summary Загрузить файл
// @Tags upload
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "File to upload"
// @Success 200 {object} map[string]string
// @Router /api/v1/upload [post]
func (h *UploadHandler) UploadFile(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}

	// Проверка типа файла
	allowedExts := []string{".jpg", ".jpeg", ".png", ".gif", ".mp4", ".webm", ".mp3", ".wav", ".pdf", ".doc", ".docx", ".txt"}
	ext := filepath.Ext(file.Filename)
	valid := false
	for _, allowed := range allowedExts {
		if ext == allowed {
			valid = true
			break
		}
	}

	if !valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file type not allowed"})
		return
	}

	// Генерация уникального имени
	filename := fmt.Sprintf("%d_%s", c.GetInt64("time"), file.Filename)
	filepath := fmt.Sprintf("%s/%s", h.uploadDir, filename)

	if err := c.SaveUploadedFile(file, filepath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	url := fmt.Sprintf("/uploads/%s", filename)

	c.JSON(http.StatusOK, gin.H{
		"url":       url,
		"filename":  file.Filename,
		"size":      file.Size,
		"file_type": getFileType(ext),
	})
}

func getFileType(ext string) string {
	imageExts := []string{".jpg", ".jpeg", ".png", ".gif"}
	videoExts := []string{".mp4", ".webm"}
	audioExts := []string{".mp3", ".wav"}

	for _, e := range imageExts {
		if ext == e {
			return "image"
		}
	}
	for _, e := range videoExts {
		if ext == e {
			return "video"
		}
	}
	for _, e := range audioExts {
		if ext == e {
			return "audio"
		}
	}
	return "file"
}

// ServeFiles раздает файлы из директории uploads
func ServeFiles(r *gin.Engine, uploadDir string) {
	r.Static("/uploads", uploadDir)
}

// GetUploadsCount godoc
// @Summary Получить количество загрузок
// @Tags upload
// @Produce json
// @Success 200 {object} map[string]int
// @Router /api/v1/uploads [get]
func (h *UploadHandler) GetUploadsCount(c *gin.Context) {
	// Заглушка для примера
	c.JSON(http.StatusOK, gin.H{"count": 0})
}
