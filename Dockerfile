# 使用 Go 官方鏡像作為建構階段
FROM golang:1.21-alpine AS builder

# 安裝必要的依賴
RUN apk add --no-cache git ca-certificates tzdata

# 設置工作目錄
WORKDIR /app

# 複製 go mod 文件
COPY go.mod go.sum ./

# 下載依賴
RUN go mod download

# 複製源碼
COPY *.go ./

# 建構應用程序
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o telegraph-bot .

# 使用 Chrome 鏡像作為運行階段
FROM zenika/alpine-chrome:with-chromium

# 切換到 root 用戶來安裝依賴
USER root

# 安裝必要的依賴
RUN apk add --no-cache ca-certificates tzdata

# 創建非 root 用戶
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

# 設置工作目錄
WORKDIR /app

# 從建構階段複製二進制文件
COPY --from=builder /app/telegraph-bot .

# 創建下載目錄
RUN mkdir -p downloads && chown -R appuser:appgroup /app

# 切換到非 root 用戶
USER appuser

# 設置環境變量
ENV DOWNLOAD_PATH=/app/downloads

# 暴露端口（如果需要）
# EXPOSE 8080

# 運行應用程序
CMD ["./telegraph-bot"]
