# Telegraph Image Download Bot

这是一个用 Go 语言编写的 Telegram bot，可以自动检测 Telegraph 链接，下载其中的所有图片，打包成 ZIP 文件并发送回 Telegram。

## 🚀 快速開始

一條指令即可部署：

```bash
docker run -d --name telegraph-bot \
  -v ./downloads:/app/downloads \
  -e TELEGRAM_API_TOKEN="你的bot-token" \
  --restart unless-stopped \
  --security-opt seccomp=unconfined \
  --shm-size=2gb \
  ghcr.io/123hi123/telegraph-parser:latest
```

> **注意**：請將 `你的bot-token` 替換為你從 [@BotFather](https://t.me/BotFather) 獲得的實際 token。

## 🎯 Qwen Refresh Token 獲取

如果您需要獲取 Qwen Chat 的 refresh token，我們提供了完整的工具集：

### 一鍵獲取（推薦）
```bash
# 進入工具目錄
cd refreshtoken/qwenchat/

# 安裝依賴
pip install DrissionPage

# 一鍵獲取
python3 one_click_token.py
```

**只需要：**
1. 運行腳本 → 2. 手動登入一次 → 3. 點擊授權 → 4. 完成！

### 完整工具集
查看 [refreshtoken/qwenchat/](refreshtoken/qwenchat/) 目錄獲取：
- 📖 詳細操作指南
- 🛠️ 多種腳本選項（Python、Node.js、Go、Shell）
- 🔍 Client ID 自動發現工具
- 📋 技術文檔和故障排除

## 功能特点

- ✅ 自動檢測消息中的 `telegra.ph` 鏈接
- ✅ 使用無頭瀏覽器解析 Telegraph 頁面
- ✅ 下載頁面中的所有圖片
- ✅ 將圖片打包成 ZIP 文件
- ✅ **使用 reply 方式發送 ZIP 文件**
- ✅ **支援管理員權限模式** - Bot 有管理員權限的群組中自動運行
- ✅ **支援私聊模式** - 與 Bot 直接對話
- ✅ 自動清理臨時文件

## 依赖

该项目依赖于以下包：
- `github.com/go-telegram-bot-api/telegram-bot-api/v5` - Telegram Bot API
- `github.com/chromedp/chromedp` - 无头浏览器控制

## 安装

1. 确保已安装 Go 1.21 或更高版本
2. 确保系统已安装 Chrome 或 Chromium 浏览器
3. 克隆或下载项目代码
4. 安装依赖：

```bash
go mod tidy
```

## 配置

### 必需的環境變數

- `TELEGRAM_API_TOKEN`：你的 Telegram bot API 令牌

### 可選的環境變數

- `DOWNLOAD_PATH`：圖片下載到本地的文件夾路徑（預設 `./downloads`）
- `HTTP_PROXY`：用於訪問 Telegram 和下載圖片的 HTTP 代理
- `DEBUG`：啟用除錯模式（設為 "true" 或 "1"）

### 獲取 Telegram Bot Token

1. 在 Telegram 中找到 [@BotFather](https://t.me/BotFather)
2. 發送 `/newbot` 命令創建新 bot
3. 按照提示設置 bot 名稱和用戶名
4. 獲取 API token

**不再需要手動設置 Chat ID！** Bot 現在會自動檢查管理員權限。

## 使用方法

### 新的管理員權限模式（推薦）

1. 將 Bot 添加到群組中
2. 給予 Bot **管理員權限**
3. 在群組中發送包含 `telegra.ph` 鏈接的消息
4. Bot 會自動：
   - 檢測 Telegraph 鏈接
   - 使用無頭瀏覽器訪問頁面
   - 提取所有圖片鏈接
   - 下載圖片並打包成 ZIP
   - **使用 reply 方式回覆**處理結果

### 設置環境變數

**只需要一個必要的環境變數！** 🤖

```bash
export TELEGRAM_API_TOKEN="your-bot-token"
```

**可選的環境變數：**

```bash
export DOWNLOAD_PATH="./downloads"     # 下載目錄，預設 ./downloads
export HTTP_PROXY="http://proxy:8080"  # 代理設置，可選
export DEBUG="true"                    # 除錯模式，可選
```

**無需設置 `ALLOWED_CHAT_ID`！** Bot 現在會自動檢查管理員權限。

### 編譯和運行

```bash
go build
./telegraph-image-bot
```

## Docker 部署

### 使用 GitHub Container Registry（推薦）

直接使用預構建的 Docker 鏡像：

```bash
docker run -d --name telegraph-bot \
  -v ./downloads:/app/downloads \
  -e TELEGRAM_API_TOKEN="your-bot-token" \
  --restart unless-stopped \
  --security-opt seccomp=unconfined \
  --shm-size=2gb \
  ghcr.io/123hi123/telegraph-parser:latest
```

### 本地構建

如果你想本地構建鏡像：

```bash
# 1. 構建 Docker 鏡像
docker build -t telegraph-image-bot .

# 2. 運行容器
```bash
# 2. 運行容器
docker run -d --name telegraph-bot 
  -v ./downloads:/app/downloads 
  -e TELEGRAM_API_TOKEN="your-bot-token" 
  --restart unless-stopped 
  --security-opt seccomp=unconfined 
  --shm-size=2gb 
  telegraph-image-bot
```
```

### 完整配置示例

```bash
docker run -d --name telegraph-bot \
  -v ./downloads:/app/downloads \
  -e TELEGRAM_API_TOKEN="your-bot-token" \
  -e HTTP_PROXY="http://proxy:8080" \
  -e DEBUG="true" \
  --restart unless-stopped \
  --security-opt seccomp=unconfined \
  --shm-size=2gb \
  ghcr.io/123hi123/telegraph-parser:latest
```

### Docker Compose

創建 `docker-compose.yml` 文件：

```yaml
version: '3.8'

services:
  telegraph-bot:
    image: ghcr.io/123hi123/telegraph-parser:latest
    container_name: telegraph-bot
    restart: unless-stopped
    environment:
      - TELEGRAM_API_TOKEN=your-bot-token
      # - HTTP_PROXY=http://proxy:8080  # 可選
      # - DEBUG=true                    # 可選
    volumes:
      - ./downloads:/app/downloads
```

然後運行：

```bash
docker-compose up -d
```

## 🔄 自動構建

此專案配置了 GitHub Actions，會自動：

- 在推送到 `main` 或 `master` 分支時構建 Docker 鏡像
- 在創建新標籤時發布版本化鏡像
- 支援多平台構建（AMD64 和 ARM64）
- 自動推送到 GitHub Container Registry

### 可用的鏡像標籤

- `ghcr.io/123hi123/telegraph-parser:latest` - 最新版本
- `ghcr.io/123hi123/telegraph-parser:main` - 主分支版本
- `ghcr.io/123hi123/telegraph-parser:v1.0.0` - 特定版本（如果有標籤）

## 注意事项

- ✅ 確保系統已安裝 Chrome 或 Chromium 瀏覽器
- ✅ 下載的圖片會臨時保存在本地，ZIP 文件發送後會自動清理
- ✅ **支援管理員權限模式** - Bot 有管理員權限的群組中自動運行
- ✅ **支援私聊模式** - 與 Bot 直接對話
- ✅ 支援代理設置，適用於網路受限環境
- ✅ **自動清理機制** - 發送完成後自動刪除所有臨時文件

## 故障排除

### Docker 中的 Chrome 沙盒錯誤

如果在 Docker 中遇到以下錯誤：
```
Failed to move to new namespace: PID namespaces supported, Network namespace supported, but failed: errno = Operation not permitted
```

**解決方案 1：** 使用推薦的 Docker 運行參數（已包含在上述命令中）：
```bash
docker run -d --name telegraph-bot \
  -v ./downloads:/app/downloads \
  -e TELEGRAM_API_TOKEN="your-bot-token" \
  --restart unless-stopped \
  --security-opt seccomp=unconfined \
  --shm-size=2gb \
  ghcr.io/123hi123/telegraph-parser:latest
```

**解決方案 2：** 如果仍有問題，可以添加更多權限：
```bash
docker run -d --name telegraph-bot \
  -v ./downloads:/app/downloads \
  -e TELEGRAM_API_TOKEN="your-bot-token" \
  --restart unless-stopped \
  --security-opt seccomp=unconfined \
  --cap-add=SYS_ADMIN \
  --shm-size=2gb \
  ghcr.io/123hi123/telegraph-parser:latest
```

**解決方案 3：** 對於某些 VPS 環境，可能需要特權模式：
```bash
docker run -d --name telegraph-bot \
  -v ./downloads:/app/downloads \
  -e TELEGRAM_API_TOKEN="your-bot-token" \
  --restart unless-stopped \
  --privileged \
  --shm-size=2gb \
  ghcr.io/123hi123/telegraph-parser:latest
```

### 記憶體不足錯誤

如果遇到記憶體相關錯誤，增加共享記憶體：
```bash
--shm-size=4gb  # 增加到 4GB
```

### 代理設置問題

如果在有代理的環境中使用，確保正確設置環境變數：
```bash
-e HTTP_PROXY="http://your-proxy:port" \
-e HTTPS_PROXY="http://your-proxy:port"
```

## 示例

### 群組使用（推薦）
1. 將 Bot 添加到群組並給予管理員權限
2. 在群組中發送：
```
https://telegra.ph/example-page-01-01
```

3. Bot 會回復：
```
↳ 检测到 Telegraph 链接，开始解析图片...
↳ 找到 28 张图片，开始下载...
↳ 图片下载完成！
```

4. 然後 **reply** 發送包含所有圖片的 ZIP 文件

### 私聊使用
與 Bot 直接私聊，發送 Telegraph 鏈接即可獲得 ZIP 文件。

### 實際測試結果
使用真實鏈接測試：
- **鏈接**: `https://telegra.ph/ehentai-3457889-a79b9ae264-08-16`
- **結果**: 成功找到 **45 張圖片**並打包成 ZIP

## 📦 專案結構

```
telegraph-parser/
├── main.go              # 主程序入口
├── config.go            # 配置管理
├── telegram.go          # Telegram Bot 處理
├── downloader.go        # 圖片下載和ZIP打包
├── simple_telegraph.go  # Telegraph API解析器（推薦）
├── telegraph.go         # 瀏覽器解析器（備用）
├── Dockerfile           # Docker 構建文件
├── docker-compose.yml   # Docker Compose 配置
├── .github/workflows/   # GitHub Actions 工作流
│   └── docker-build.yml # 自動構建 Docker 鏡像
├── go.mod              # Go 模組定義
├── go.sum              # Go 依賴鎖定
└── README.md           # 專案文檔
```
