package storage

import "fmt"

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
