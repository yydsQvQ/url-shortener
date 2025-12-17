package storage

// Storage interface defines methods for URL shortening and retrieval.
// 定义一个存储接口，包含Shorten和UnShorten方法
type Storage interface {
	Shorten(url string) (string, error)   // 生成短链接
	UnShorten(sid string) (string, error) // 还原短链接
}
