package services

import (
	"sync"
	"time"
)

// CacheItem 缓存项
type CacheItem struct {
	Data      interface{}
	ExpiresAt time.Time
}

// Cache 缓存服务
type Cache struct {
	items map[string]*CacheItem
	mu    sync.RWMutex
	ttl   time.Duration
}

// NewCache 创建缓存服务
func NewCache(ttl time.Duration) *Cache {
	cache := &Cache{
		items: make(map[string]*CacheItem),
		ttl:   ttl,
	}

	// 启动后台清理过期缓存
	go cache.cleanupExpired()

	return cache
}

// Set 设置缓存
func (c *Cache) Set(key string, data interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items[key] = &CacheItem{
		Data:      data,
		ExpiresAt: time.Now().Add(c.ttl),
	}
}

// Get 获取缓存
func (c *Cache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, exists := c.items[key]
	if !exists {
		return nil, false
	}

	if time.Now().After(item.ExpiresAt) {
		return nil, false
	}

	return item.Data, true
}

// Delete 删除缓存
func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.items, key)
}

// Clear 清空所有缓存
func (c *Cache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items = make(map[string]*CacheItem)
}

// ClearByPrefix 清除指定前缀的缓存
func (c *Cache) ClearByPrefix(prefix string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for key := range c.items {
		if len(key) >= len(prefix) && key[:len(prefix)] == prefix {
			delete(c.items, key)
		}
	}
}

// cleanupExpired 清理过期缓存
func (c *Cache) cleanupExpired() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()
		now := time.Now()
		for key, item := range c.items {
			if now.After(item.ExpiresAt) {
				delete(c.items, key)
			}
		}
		c.mu.Unlock()
	}
}

// GetOrSet 获取缓存，如果不存在则调用 fn 获取并缓存
func (c *Cache) GetOrSet(key string, fn func() (interface{}, error)) (interface{}, error) {
	// 先尝试读取缓存
	if data, ok := c.Get(key); ok {
		return data, nil
	}

	// 缓存不存在，调用函数获取数据
	data, err := fn()
	if err != nil {
		return nil, err
	}

	// 设置缓存
	c.Set(key, data)

	return data, nil
}

// CacheKeys 缓存键常量
const (
	CacheKeyBeds        = "beds:all"
	CacheKeyBedPrefix   = "bed:"
	CacheKeyPatients    = "patients:all"
	CacheKeyPatientPrefix = "patient:"
	CacheKeyRules       = "rules:all"
	CacheKeyRulePrefix  = "rule:"
	CacheKeyGrid        = "grid:config"
	CacheKeyStatistics  = "statistics:beds"
)
