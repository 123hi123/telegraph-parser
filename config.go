package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"time"
)

// Config 配置结构
type Config struct {
	TelegramToken string
	AllowedChatID int64
	DownloadPath  string
	HTTPProxy     string
	Debug         bool
	Timeout       time.Duration
}

// LoadConfig 从环境变量加载配置
func LoadConfig() *Config {
	config := &Config{
		DownloadPath: "./downloads",
		Debug:        false,
		Timeout:      30 * time.Second,
	}

	// 必需的环境变量
	config.TelegramToken = os.Getenv("TELEGRAM_API_TOKEN")
	if config.TelegramToken == "" {
		log.Fatal("Please set TELEGRAM_API_TOKEN environment variable")
	}

	// ALLOWED_CHAT_ID 现在是可选的（用于兼容性）
	allowedChatIDStr := os.Getenv("ALLOWED_CHAT_ID")
	if allowedChatIDStr != "" {
		parsedID, err := strconv.ParseInt(allowedChatIDStr, 10, 64)
		if err != nil {
			log.Printf("Warning: Invalid chat ID: %v", err)
		} else {
			config.AllowedChatID = parsedID
		}
	}

	// 可选的环境变量
	if downloadPath := os.Getenv("DOWNLOAD_PATH"); downloadPath != "" {
		config.DownloadPath = downloadPath
	}

	config.HTTPProxy = os.Getenv("HTTP_PROXY")

	if debug := os.Getenv("DEBUG"); debug == "true" || debug == "1" {
		config.Debug = true
	}

	if timeoutStr := os.Getenv("TIMEOUT"); timeoutStr != "" {
		if timeout, err := time.ParseDuration(timeoutStr); err == nil {
			config.Timeout = timeout
		}
	}

	return config
}

// Validate 验证配置
func (c *Config) Validate() error {
	if c.TelegramToken == "" {
		return fmt.Errorf("telegram token is required")
	}
	// AllowedChatID 现在是可选的，不再强制要求
	return nil
}
