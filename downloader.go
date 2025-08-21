package main

import (
	"archive/zip"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// ImageDownloader 图片下载器
type ImageDownloader struct {
	httpClient   *http.Client
	downloadPath string
}

// NewImageDownloader 创建新的图片下载器
func NewImageDownloader(httpClient *http.Client, downloadPath string) *ImageDownloader {
	return &ImageDownloader{
		httpClient:   httpClient,
		downloadPath: downloadPath,
	}
}

// DownloadAndZipImages 下载图片并打包成ZIP
func (d *ImageDownloader) DownloadAndZipImages(imageURLs []string, title string) (string, error) {
	if len(imageURLs) == 0 {
		return "", fmt.Errorf("no images to download")
	}

	// 创建临时目录
	timestamp := time.Now().Unix()
	tempDir := filepath.Join(d.downloadPath, fmt.Sprintf("temp_%d", timestamp))
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// 下载所有图片
	successCount := 0
	for i, imageURL := range imageURLs {
		ext := getFileExtension(imageURL)
		if ext == "" {
			ext = "jpg" // 默认扩展名
		}
		
		filename := fmt.Sprintf("image_%03d.%s", i+1, ext)
		filePath := filepath.Join(tempDir, filename)

		err := d.downloadFile(imageURL, filePath)
		if err != nil {
			fmt.Printf("Failed to download image %s: %v\n", imageURL, err)
			continue
		}
		successCount++
	}

	if successCount == 0 {
		return "", fmt.Errorf("failed to download any images")
	}

	// 创建ZIP文件名
	zipFilename := d.generateZipFilename(title, timestamp)
	zipPath := filepath.Join(d.downloadPath, zipFilename)

	// 创建ZIP文件
	err := d.createZipFile(tempDir, zipPath)
	if err != nil {
		return "", fmt.Errorf("failed to create zip file: %v", err)
	}

	return zipPath, nil
}

// downloadFile 下载单个文件
func (d *ImageDownloader) downloadFile(url, filepath string) error {
	resp, err := d.httpClient.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %s", resp.Status)
	}

	file, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(file, resp.Body)
	return err
}

// createZipFile 创建ZIP文件
func (d *ImageDownloader) createZipFile(sourceDir, zipPath string) error {
	zipFile, err := os.Create(zipPath)
	if err != nil {
		return err
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	return filepath.Walk(sourceDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		relPath, err := filepath.Rel(sourceDir, path)
		if err != nil {
			return err
		}

		zipEntry, err := zipWriter.Create(relPath)
		if err != nil {
			return err
		}

		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()

		_, err = io.Copy(zipEntry, file)
		return err
	})
}

// generateZipFilename 生成ZIP文件名
func (d *ImageDownloader) generateZipFilename(title string, timestamp int64) string {
	// 清理标题，移除特殊字符
	cleanTitle := strings.ReplaceAll(title, " ", "_")
	// 使用简单的字符替换，保留字母、数字、下划线、连字符
	cleanTitle = regexp.MustCompile(`[^a-zA-Z0-9\-_]`).ReplaceAllString(cleanTitle, "")

	if len(cleanTitle) > 50 {
		cleanTitle = cleanTitle[:50]
	}

	if cleanTitle == "" {
		cleanTitle = "telegraph_images"
	}

	return fmt.Sprintf("%s_%d.zip", cleanTitle, timestamp)
}

// getFileExtension 从URL获取文件扩展名
func getFileExtension(url string) string {
	// 从URL中提取文件扩展名
	parts := strings.Split(url, ".")
	if len(parts) > 1 {
		ext := strings.ToLower(parts[len(parts)-1])
		// 移除查询参数
		if idx := strings.Index(ext, "?"); idx != -1 {
			ext = ext[:idx]
		}
		// 验证是否为图片扩展名
		validExts := map[string]bool{
			"jpg": true, "jpeg": true, "png": true, "gif": true,
			"webp": true, "bmp": true, "svg": true,
		}
		if validExts[ext] {
			return ext
		}
	}
	return ""
}
