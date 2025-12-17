package main

import "fmt"

// URLshortener(simple version)
// URL短链接生成器(简单版)

// Storage interface defines methods for URL shortening and retrieval.
// 定义一个存储接口，包含Shorten和UnShorten方法
type Storage interface {
	Shorten(url string) (string, error)   // 生成短链接
	UnShorten(sid string) (string, error) // 还原短链接
}

// MockStorage is a mock implementation of the Storage interface.
// 创建一个MockStorage结构体，实现Storage接口
type MockStorage struct {
	data map[string]string // 用于存储短链接和还原短链接的映射
}

// NewMockStorage creates a new instance of MockStorage.
// 创建一个新的MockStorage实例
func NewMockStorage() *MockStorage {
	return &MockStorage{
		data: make(map[string]string), // 初始化数据映射
	}
}

// Shorten generates a fixed short URL identifier for a given original URL.
// 简单地将URL映射到一个递增的数字字符串
func (m *MockStorage) Shorten(url string) (string, error) {
	sid := fmt.Sprintf("%d", len(m.data)+1) // 生成短链接ID,从1开始递增
	m.data[sid] = url
	return sid, nil
}

// UnShorten returns a fixed original URL for a given short URL identifier.
// 根据短链接ID返回对应的原始链接
func (m *MockStorage) UnShorten(sid string) (string, error) {
	url, ok := m.data[sid]
	if !ok {
		return "", fmt.Errorf("not found")
	}
	return url, nil
}

// Service provides URL shortening and retrieval functionalities.
// 创建一个Service结构体，包含Storage接口
type Service struct {
	storage Storage
}

// NewService creates a new Service with the given Storage.
// 创建一个新的Service实例
func NewService(s Storage) *Service {
	return &Service{
		storage: s,
	}
}

func main() {
	// Initialize the mock storage and service
	// 初始化MockStorage和Service
	storage := NewMockStorage()
	service := NewService(storage)

	// Shorten and UnShorten example
	// 示例：生成短链接并还原长链接
	sid1, _ := service.storage.Shorten("https://example1.com")
	url1, _ := service.storage.UnShorten(sid1)

	sid2, _ := service.storage.Shorten("https://example2.com")
	url2, _ := service.storage.UnShorten(sid2)

	sid3, _ := service.storage.Shorten("https://example3.com")
	url3, _ := service.storage.UnShorten(sid3)

	fmt.Println("短链接:", sid1, sid2, sid3)
	fmt.Println("原始链接:", url1, url2, url3)
}
