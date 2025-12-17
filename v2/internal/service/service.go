package service

import (
	"url-shortener/v2/internal/storage"
)

// Service provides URL shortening and retrieval functionalities.
// 创建一个Service结构体，包含Storage接口
type Service struct {
	storage storage.Storage
}

// NewService creates a new Service with the given Storage.
// 创建一个新的Service实例
func NewService(s storage.Storage) *Service {
	return &Service{
		storage: s,
	}
}

func (s *Service) Shorten(url string) (string, error) {
	return s.storage.Shorten(url)
}

func (s *Service) UnShorten(short string) (string, error) {
	return s.storage.UnShorten(short)
}
