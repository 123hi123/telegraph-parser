package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// SimpleTelegraphParser 簡單的Telegraph解析器
type SimpleTelegraphParser struct {
	httpClient *http.Client
	timeout    time.Duration
}

// TelegraphContent Telegraph內容結構
type TelegraphContent struct {
	Tag      string                   `json:"tag,omitempty"`
	Attrs    map[string]interface{}   `json:"attrs,omitempty"`
	Children []TelegraphContent       `json:"children,omitempty"`
	Text     string                   `json:",omitempty"`
}

// TelegraphPage Telegraph頁面結構
type TelegraphPage struct {
	Path        string             `json:"path"`
	URL         string             `json:"url"`
	Title       string             `json:"title"`
	Description string             `json:"description"`
	AuthorName  string             `json:"author_name,omitempty"`
	AuthorURL   string             `json:"author_url,omitempty"`
	ImageURL    string             `json:"image_url,omitempty"`
	Content     []TelegraphContent `json:"content"`
	Views       int                `json:"views"`
	CanEdit     bool               `json:"can_edit,omitempty"`
}

// TelegraphResponse Telegraph API響應結構
type TelegraphResponse struct {
	OK     bool          `json:"ok"`
	Result TelegraphPage `json:"result"`
}

// NewSimpleTelegraphParser 創建新的簡單Telegraph解析器
func NewSimpleTelegraphParser(timeout time.Duration) *SimpleTelegraphParser {
	return &SimpleTelegraphParser{
		httpClient: &http.Client{
			Timeout: timeout,
		},
		timeout: timeout,
	}
}

// IsTelegraphURL 檢查是否為Telegraph鏈接
func (stp *SimpleTelegraphParser) IsTelegraphURL(text string) bool {
	re := regexp.MustCompile(`https?://telegra\.ph/[^\s]+`)
	return re.MatchString(text)
}

// ExtractTelegraphURL 從文本中提取Telegraph鏈接
func (stp *SimpleTelegraphParser) ExtractTelegraphURL(text string) string {
	re := regexp.MustCompile(`https?://telegra\.ph/[^\s]+`)
	matches := re.FindStringSubmatch(text)
	if len(matches) > 0 {
		return matches[0]
	}
	return ""
}

// GetPageTitle 獲取Telegraph頁面標題
func (stp *SimpleTelegraphParser) GetPageTitle(telegraphURL string) (string, error) {
	page, err := stp.getPageData(telegraphURL)
	if err != nil {
		return "telegraph_images", nil // 使用默認標題
	}
	
	if page.Title != "" {
		return page.Title, nil
	}
	
	return "telegraph_images", nil
}

// GetImageURLs 從Telegraph頁面獲取所有圖片鏈接
func (stp *SimpleTelegraphParser) GetImageURLs(telegraphURL string) ([]string, error) {
	page, err := stp.getPageData(telegraphURL)
	if err != nil {
		return nil, fmt.Errorf("failed to get page data: %v", err)
	}
	
	var imageURLs []string
	stp.extractImagesFromContent(page.Content, &imageURLs)
	
	// 去重
	uniqueURLs := make([]string, 0)
	seen := make(map[string]bool)
	for _, url := range imageURLs {
		if !seen[url] && url != "" {
			seen[url] = true
			uniqueURLs = append(uniqueURLs, url)
		}
	}
	
	return uniqueURLs, nil
}

// getPageData 獲取Telegraph頁面數據
func (stp *SimpleTelegraphParser) getPageData(telegraphURL string) (*TelegraphPage, error) {
	// 從URL中提取路徑
	path := stp.extractPathFromURL(telegraphURL)
	if path == "" {
		return nil, fmt.Errorf("invalid Telegraph URL")
	}
	
	// 構建API URL
	apiURL := fmt.Sprintf("https://api.telegra.ph/getPage/%s?return_content=true", path)
	
	// 發送HTTP請求
	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}
	
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")
	
	resp, err := stp.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %v", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status: %d", resp.StatusCode)
	}
	
	// 讀取響應
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}
	
	// 解析JSON
	var response TelegraphResponse
	err = json.Unmarshal(body, &response)
	if err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %v", err)
	}
	
	if !response.OK {
		return nil, fmt.Errorf("API returned error")
	}
	
	return &response.Result, nil
}

// extractPathFromURL 從Telegraph URL中提取路徑
func (stp *SimpleTelegraphParser) extractPathFromURL(url string) string {
	// 移除協議和域名
	re := regexp.MustCompile(`https?://telegra\.ph/(.+)`)
	matches := re.FindStringSubmatch(url)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}

// extractImagesFromContent 從Telegraph內容中提取圖片URLs
func (stp *SimpleTelegraphParser) extractImagesFromContent(content []TelegraphContent, imageURLs *[]string) {
	for _, item := range content {
		// 檢查是否為圖片標籤
		if item.Tag == "img" && item.Attrs != nil {
			if src, ok := item.Attrs["src"].(string); ok && src != "" {
				// 確保URL是完整的
				if strings.HasPrefix(src, "/") {
					src = "https://telegra.ph" + src
				}
				*imageURLs = append(*imageURLs, src)
			}
		}
		
		// 檢查是否為figure標籤（通常包含圖片）
		if item.Tag == "figure" && len(item.Children) > 0 {
			stp.extractImagesFromContent(item.Children, imageURLs)
		}
		
		// 遞歸檢查子元素
		if len(item.Children) > 0 {
			stp.extractImagesFromContent(item.Children, imageURLs)
		}
	}
}




