package middleware

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// cacheEntry 缓存条目结构
type cacheEntry struct {
	Body       []byte
	Headers    http.Header
	StatusCode int
	ExpiresAt  time.Time
}

// 缓存存储
var cacheStore = make(map[string]*cacheEntry)
var cacheMutex sync.RWMutex

// CacheMiddleware 缓存中间件
type CacheMiddleware struct {
	cacheDuration time.Duration
}

// NewCacheMiddleware 创建缓存中间件
func NewCacheMiddleware(cacheDuration time.Duration) *CacheMiddleware {
	return &CacheMiddleware{
		cacheDuration: cacheDuration,
	}
}

// ServeHTTP 实现中间件接口
func (cm *CacheMiddleware) ServeHTTP(c *gin.Context) {
	// 只缓存GET请求
	if c.Request.Method != "GET" {
		c.Next()
		return
	}

	// 生成缓存键
	cacheKey := generateCacheKey(c)

	// 尝试从缓存中获取响应
	if entry := cm.getCachedResponse(cacheKey); entry != nil {
		c.Data(entry.StatusCode, entry.Headers.Get("Content-Type"), entry.Body)
		c.Abort()
		return
	}

	// 创建一个响应捕获器
	responseWriter := &captureResponseWriter{
		ResponseWriter: c.Writer,
		body:           bytes.NewBuffer(nil),
	}
	c.Writer = responseWriter

	// 处理请求
	c.Next()

	// 缓存响应
	entry := &cacheEntry{
		Body:       responseWriter.body.Bytes(),
		Headers:    c.Writer.Header(),
		StatusCode: c.Writer.Status(),
		ExpiresAt:  time.Now().Add(cm.cacheDuration),
	}
	cm.cacheResponse(cacheKey, entry)
}

// captureResponseWriter 用于捕获响应

type captureResponseWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

// Write 实现Write接口
func (crw *captureResponseWriter) Write(b []byte) (int, error) {
	crw.body.Write(b)
	return crw.ResponseWriter.Write(b)
}

// generateCacheKey 生成缓存键
func generateCacheKey(c *gin.Context) string {
	// 包含路径和查询参数
	return fmt.Sprintf("%s:%s", c.Request.URL.Path, c.Request.URL.RawQuery)
}

// getCachedResponse 从缓存获取响应
func (cm *CacheMiddleware) getCachedResponse(key string) *cacheEntry {
	cacheMutex.RLock()
	defer cacheMutex.RUnlock()

	entry, exists := cacheStore[key]
	if !exists {
		return nil
	}

	// 检查是否过期
	if time.Now().After(entry.ExpiresAt) {
		// 过期了，在锁外删除（避免在读取锁内修改）
		go cm.deleteCache(key)
		return nil
	}

	return entry
}

// cacheResponse 缓存响应
func (cm *CacheMiddleware) cacheResponse(key string, entry *cacheEntry) {
	cacheMutex.Lock()
	defer cacheMutex.Unlock()

	// 定期清理过期缓存
	go cm.cleanupExpiredCache()

	cacheStore[key] = entry
}

// deleteCache 删除缓存
func (cm *CacheMiddleware) deleteCache(key string) {
	cacheMutex.Lock()
	defer cacheMutex.Unlock()
	delete(cacheStore, key)
}

// cleanupExpiredCache 清理过期缓存
func (cm *CacheMiddleware) cleanupExpiredCache() {
	cacheMutex.Lock()
	defer cacheMutex.Unlock()

	now := time.Now()
	for key, entry := range cacheStore {
		if now.After(entry.ExpiresAt) {
			delete(cacheStore, key)
		}
	}
}

// InvalidateCache 使特定路径的缓存失效
func InvalidateCache(pattern string) {
	cacheMutex.Lock()
	defer cacheMutex.Unlock()

	for key := range cacheStore {
		if strings.Contains(key, pattern) {
			delete(cacheStore, key)
		}
	}
}
