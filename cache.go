package cache

import "github.com/gogf/gf/v2/container/gvar"

// 缓存接口定义
// 后面再添加新的
// 依靠gvar.Var的能力实现存储多种类型
type Cache interface {
	Get(key string) (*gvar.Var, bool)
	Set(key string, data any, ttl ...int)
	Delete(key string)
	Keys() []string
}

var cache Cache

// 设置缓存实例
func SetCache(c Cache) {
	cache = c
}

func Get[T any](key string) (T, bool) {
	var res T
	if cache == nil {
		InitLRUCache()
	}
	val, ok := cache.Get(key)
	if !ok {
		return res, false
	}
	err := val.Scan(&res)
	return res, err == nil
}

func GetVal(key string) (*gvar.Var, bool) {
	if cache == nil {
		InitLRUCache()
	}
	return cache.Get(key)
}

func Set(key string, data any, ttl ...int) {
	if cache == nil {
		InitLRUCache()
	}
	cache.Set(key, data, ttl...)
}

func Delete(key string) {
	if cache == nil {
		InitLRUCache()
	}
	cache.Delete(key)
}

func Keys() []string {
	if cache == nil {
		InitLRUCache()
	}
	return cache.Keys()
}

func GetString(key string) string {
	val, ok := Get[string](key)
	if !ok {
		return ""
	}
	return val
}

func GetInt(key string) int {
	val, ok := Get[int](key)
	if !ok {
		return 0
	}
	return val
}

func FlushAll() {
	for _, key := range Keys() {
		Delete(key)
	}
}
