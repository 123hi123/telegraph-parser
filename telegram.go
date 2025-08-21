package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// TelegramBot Telegram bot处理器
type TelegramBot struct {
	bot    *tgbotapi.BotAPI
	config *Config
}

// NewTelegramBot 创建新的Telegram bot处理器
func NewTelegramBot(bot *tgbotapi.BotAPI, config *Config) *TelegramBot {
	return &TelegramBot{
		bot:    bot,
		config: config,
	}
}

// SendMessage 发送文本消息
func (tb *TelegramBot) SendMessage(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	_, err := tb.bot.Send(msg)
	if err != nil {
		log.Printf("Error sending message: %v", err)
	}
}

// ReplyMessage 回复消息
func (tb *TelegramBot) ReplyMessage(message *tgbotapi.Message, text string) {
	msg := tgbotapi.NewMessage(message.Chat.ID, text)
	msg.ReplyToMessageID = message.MessageID
	_, err := tb.bot.Send(msg)
	if err != nil {
		log.Printf("Error sending reply message: %v", err)
	}
}

// ReplyZipFile 回复ZIP文件
func (tb *TelegramBot) ReplyZipFile(message *tgbotapi.Message, zipPath string) error {
	file, err := os.Open(zipPath)
	if err != nil {
		return fmt.Errorf("failed to open zip file: %v", err)
	}
	defer file.Close()

	// 检查文件大小（Telegram限制50MB）
	fileInfo, err := file.Stat()
	if err != nil {
		return fmt.Errorf("failed to get file info: %v", err)
	}

	const maxFileSize = 50 * 1024 * 1024 // 50MB
	if fileInfo.Size() > maxFileSize {
		return fmt.Errorf("file too large: %d bytes (max: %d bytes)", fileInfo.Size(), maxFileSize)
	}

	// 读取文件内容
	fileBytes := make([]byte, fileInfo.Size())
	_, err = file.Read(fileBytes)
	if err != nil {
		return fmt.Errorf("failed to read file: %v", err)
	}

	// 创建文档消息
	fileReader := tgbotapi.FileBytes{
		Name:  filepath.Base(zipPath),
		Bytes: fileBytes,
	}

	doc := tgbotapi.NewDocument(message.Chat.ID, fileReader)
	doc.Caption = fmt.Sprintf("Telegraph 图片打包下载完成\n文件大小: %.2f MB", float64(fileInfo.Size())/(1024*1024))
	doc.ReplyToMessageID = message.MessageID

	_, err = tb.bot.Send(doc)
	if err != nil {
		return fmt.Errorf("failed to send document: %v", err)
	}

	return nil
}

// SendPhoto 发送图片
func (tb *TelegramBot) SendPhoto(chatID int64, photoPath string, caption string) error {
	file, err := os.Open(photoPath)
	if err != nil {
		return fmt.Errorf("failed to open photo: %v", err)
	}
	defer file.Close()

	fileBytes, err := io.ReadAll(file)
	if err != nil {
		return fmt.Errorf("failed to read photo: %v", err)
	}

	photoReader := tgbotapi.FileBytes{
		Name:  filepath.Base(photoPath),
		Bytes: fileBytes,
	}

	photo := tgbotapi.NewPhoto(chatID, photoReader)
	photo.Caption = caption

	_, err = tb.bot.Send(photo)
	if err != nil {
		return fmt.Errorf("failed to send photo: %v", err)
	}

	return nil
}

// IsGroupAdmin 检查Bot是否有管理员权限
func (tb *TelegramBot) IsGroupAdmin(message *tgbotapi.Message) bool {
	// 如果是私聊，允许处理
	if !tb.IsGroupFromMessage(message) {
		return true
	}

	// 获取群组管理员列表
	admins, err := tb.bot.GetChatAdministrators(tgbotapi.ChatAdministratorsConfig{
		ChatConfig: tgbotapi.ChatConfig{ChatID: message.Chat.ID},
	})
	if err != nil {
		log.Printf("Error getting chat administrators: %v", err)
		return false
	}

	// 检查Bot是否为管理员
	botUser := tb.bot.Self
	for _, admin := range admins {
		if admin.User.ID == botUser.ID {
			return true
		}
	}

	return false
}

// IsGroup 检查是否为群组聊天（从消息中获取）
func (tb *TelegramBot) IsGroupFromMessage(message *tgbotapi.Message) bool {
	chatType := message.Chat.Type
	return chatType == "group" || chatType == "supergroup"
}

// IsAuthorized 检查用户是否有权限（现在检查管理权限）
func (tb *TelegramBot) IsAuthorized(message *tgbotapi.Message) bool {
	return tb.IsGroupAdmin(message)
}

// LogUnauthorizedAccess 记录未授权访问
func (tb *TelegramBot) LogUnauthorizedAccess(message *tgbotapi.Message) {
	log.Printf("Unauthorized access attempt from chat ID: %d (Bot lacks admin privileges)", message.Chat.ID)
}
