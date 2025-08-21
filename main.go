package main

import (
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
	// 加载配置
	config := LoadConfig()
	if err := config.Validate(); err != nil {
		log.Fatalf("Invalid configuration: %v", err)
	}

	// 创建下载目录
	if err := os.MkdirAll(config.DownloadPath, 0755); err != nil {
		log.Fatalf("Failed to create download directory: %v", err)
	}

	// 创建组件
	httpClient := createHTTPClient(config.HTTPProxy)
	parser := NewSimpleTelegraphParser(config.Timeout)
	downloader := NewImageDownloader(httpClient, config.DownloadPath)

	// 创建 Bot
	botAPI, err := tgbotapi.NewBotAPIWithClient(config.TelegramToken, tgbotapi.APIEndpoint, httpClient)
	if err != nil {
		log.Panic(err)
	}

	botAPI.Debug = config.Debug
	bot := NewTelegramBot(botAPI, config)
	log.Printf("Authorized on account %s", botAPI.Self.UserName)

	// 設置更新輪詢，超時時間設置為60秒
	// 這個超時是告訴 Telegram Bot API 等待新消息的時間
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60 // 60秒超時

	// 等待消息
	updates := botAPI.GetUpdatesChan(u)

	for update := range updates {
		if update.Message == nil {
			continue
		}

		// 只允许Bot有管理权限的群组
		if !bot.IsAuthorized(update.Message) {
			bot.LogUnauthorizedAccess(update.Message)
			continue
		}

		// 检查消息是否包含 telegra.ph 链接
		if update.Message.Text != "" {
			if parser.IsTelegraphURL(update.Message.Text) {
				go handleTelegraphURL(bot, parser, downloader, update.Message)
			}
		}
	}
}

func createHTTPClient(httpProxy string) *http.Client {
	// Telegram API 使用長輪詢，需要更長的超時時間
	// 設置為0表示無限超時，由 Telegram Bot API 控制
	httpClient := &http.Client{
		Timeout: 0, // 無限超時，讓 Telegram API 控制
	}

	if httpProxy != "" {
		proxyURL, err := url.Parse(httpProxy)
		if err != nil {
			log.Fatalf("Invalid proxy URL: %v", err)
		}

		httpClient.Transport = &http.Transport{
			Proxy: http.ProxyURL(proxyURL),
			// 為代理連接添加適當的超時
			ResponseHeaderTimeout: 30 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
		}
	}

	return httpClient
}

func handleTelegraphURL(bot *TelegramBot, parser *SimpleTelegraphParser, downloader *ImageDownloader, message *tgbotapi.Message) {
	telegraphURL := parser.ExtractTelegraphURL(message.Text)
	if telegraphURL == "" {
		bot.ReplyMessage(message, "未找到有效的 Telegraph 链接")
		return
	}

	bot.ReplyMessage(message, "检测到 Telegraph 链接，开始解析图片...")

	// 获取页面标题
	title, err := parser.GetPageTitle(telegraphURL)
	if err != nil {
		log.Printf("Error getting page title: %v", err)
		title = "telegraph_images" // 使用默认标题
	}

	// 使用无头浏览器获取图片链接
	imageURLs, err := parser.GetImageURLs(telegraphURL)
	if err != nil {
		log.Printf("Error getting image URLs: %v", err)
		bot.ReplyMessage(message, fmt.Sprintf("解析 Telegraph 页面失败: %v", err))
		return
	}

	if len(imageURLs) == 0 {
		bot.ReplyMessage(message, "未在页面中找到图片")
		return
	}

	bot.ReplyMessage(message, fmt.Sprintf("找到 %d 张图片，开始下载...", len(imageURLs)))

	// 下载图片并打包
	zipPath, err := downloader.DownloadAndZipImages(imageURLs, title)
	if err != nil {
		log.Printf("Error downloading and zipping images: %v", err)
		bot.ReplyMessage(message, fmt.Sprintf("下载图片失败: %v", err))
		return
	}

	// 发送ZIP文件
	err = bot.ReplyZipFile(message, zipPath)
	if err != nil {
		log.Printf("Error sending zip file: %v", err)
		bot.ReplyMessage(message, fmt.Sprintf("发送文件失败: %v", err))
		return
	}

	// 清理临时文件
	os.Remove(zipPath)
	bot.ReplyMessage(message, "图片下载完成！")
}
