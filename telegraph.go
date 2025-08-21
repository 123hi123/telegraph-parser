package main

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"github.com/chromedp/chromedp"
)

// TelegraphParser Telegraph页面解析器
type TelegraphParser struct {
	timeout time.Duration
}

// NewTelegraphParser 创建新的Telegraph解析器
func NewTelegraphParser(timeout time.Duration) *TelegraphParser {
	return &TelegraphParser{
		timeout: timeout,
	}
}

// IsTelegraphURL 检查是否为Telegraph链接
func (tp *TelegraphParser) IsTelegraphURL(text string) bool {
	re := regexp.MustCompile(`https?://telegra\.ph/[^\s]+`)
	return re.MatchString(text)
}

// ExtractTelegraphURL 从文本中提取Telegraph链接
func (tp *TelegraphParser) ExtractTelegraphURL(text string) string {
	re := regexp.MustCompile(`https?://telegra\.ph/[^\s]+`)
	matches := re.FindStringSubmatch(text)
	if len(matches) > 0 {
		return matches[0]
	}
	return ""
}

// GetImageURLs 从Telegraph页面获取所有图片链接
func (tp *TelegraphParser) GetImageURLs(telegraphURL string) ([]string, error) {
	// 创建无头浏览器上下文
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("disable-extensions", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-setuid-sandbox", true),
		chromedp.Flag("disable-web-security", true),
		chromedp.Flag("disable-background-timer-throttling", true),
		chromedp.Flag("disable-backgrounding-occluded-windows", true),
		chromedp.Flag("disable-renderer-backgrounding", true),
		chromedp.Flag("single-process", true),
		chromedp.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36"),
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	// 设置超时
	ctx, cancel = context.WithTimeout(ctx, tp.timeout)
	defer cancel()

	var imageURLs []string

	// 访问页面并获取图片链接
	err := chromedp.Run(ctx,
		chromedp.Navigate(telegraphURL),
		chromedp.WaitVisible(`img`, chromedp.ByQuery),
		chromedp.Sleep(2*time.Second), // 等待页面初始加载
		
		// 强制载入所有图片，处理懒载入
		chromedp.Evaluate(`
			// 强制载入所有图片
			const images = document.querySelectorAll('img');
			images.forEach((img, index) => {
				// 移除懒载入属性
				if (img.loading === 'lazy') {
					img.loading = 'eager';
				}
				
				// 强制触发载入
				const src = img.src;
				img.src = '';
				img.src = src;
				
				// 滚动到图片位置触发载入
				img.scrollIntoView();
			});
			
			// 滚动到页面底部
			window.scrollTo(0, document.body.scrollHeight);
			return images.length;
		`, nil),
		
		chromedp.Sleep(5*time.Second), // 等待图片载入
		
		// 获取所有有效的图片URLs
		chromedp.Evaluate(`
			const images = document.querySelectorAll('img');
			const validUrls = [];
			
			images.forEach((img, index) => {
				if (img.src && img.src.startsWith('http') && !img.src.includes('data:')) {
					// 只选择尺寸大于100x100的图片（排除缩图）
					if (img.naturalWidth > 100 && img.naturalHeight > 100) {
						validUrls.push(img.src);
					}
				}
			});
			
			// 去重并返回
			const uniqueUrls = [...new Set(validUrls)];
			console.log('Found', uniqueUrls.length, 'valid images');
			uniqueUrls;
		`, &imageURLs),
	)

	if err != nil {
		return nil, fmt.Errorf("failed to parse Telegraph page: %v", err)
	}

	return imageURLs, nil
}

// GetPageTitle 获取Telegraph页面标题
func (tp *TelegraphParser) GetPageTitle(telegraphURL string) (string, error) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("disable-extensions", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-setuid-sandbox", true),
		chromedp.Flag("single-process", true),
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, tp.timeout)
	defer cancel()

	var title string

	err := chromedp.Run(ctx,
		chromedp.Navigate(telegraphURL),
		chromedp.WaitVisible(`h1`, chromedp.ByQuery),
		chromedp.Text(`h1`, &title, chromedp.ByQuery),
	)

	if err != nil {
		return "", fmt.Errorf("failed to get page title: %v", err)
	}

	return title, nil
}
