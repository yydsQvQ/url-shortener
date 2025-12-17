package main

import (
	"fmt"
	"url-shortener/v2/internal/service"
	"url-shortener/v2/internal/storage"
)

// NewMockStorage creates a new instance of MockStorage.
func main() {
	// Initialize the mock storage and service
	// 初始化MockStorage和Service
	storage := storage.NewMockStorage()
	service := service.NewService(storage)

	// Shorten and UnShorten example
	// 示例：生成短链接并还原长链接
	sid1, _ := service.Shorten("https://example1.com")
	url1, _ := service.UnShorten(sid1)

	sid2, _ := service.Shorten("https://example2.com")
	url2, _ := service.UnShorten(sid2)

	sid3, _ := service.Shorten("https://example3.com")
	url3, _ := service.UnShorten(sid3)

	fmt.Println("短链接:", sid1, sid2, sid3)
	fmt.Println("原始链接:", url1, url2, url3)
}
