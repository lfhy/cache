# Cache

一个基于 Go 语言实现的高性能缓存库，支持 LRU 算法、TTL 过期时间和磁盘持久化功能。

## 功能特性

- **LRU 缓存算法**: 实现 Least Recently Used (最近最少使用) 缓存淘汰策略
- **TTL 支持**: 支持设置缓存项的生存时间
- **磁盘持久化**: 缓存可以自动保存到磁盘并在重启后恢复
- **并发安全**: 所有操作都是线程安全的
- **可扩展设计**: 支持自定义文件系统接口
- **灵活配置**: 提供多种配置选项，如缓存容量、清理间隔等

## 为什么写这个

简单理由：项目需要

旧开发只知道用Redis做缓存，仿佛Redis就是缓存的意思，但是项目根本不大，没有那么多场景要一个远程数据库作为缓存！

而之前还编写了一个[cachex](github.com/lfhy/cachex)的库没有缓存超时控制，实际用起来不好用，所以重新写一个。

## TODO
- 支持多种存储引擎比如leveldb，redis这些
- lru支持多种存储后端，比如S3，memcache，mysql，redis这些
- 添加更多功能

## 安装

```bash
go get github.com/lfhy/cache
```

## 快速开始

```go
package main

import (
    "fmt"
    "time"
    
    "github.com/lfhy/cache"
)

func main() {
    // 初始化默认 LRU 缓存
    // 不执行也行，会自动初始化
    cache.InitLRUCache()
    
    // 设置缓存项，有效期为 1 小时
    cache.Set("key1", "value1", 3600)
    
    // 获取缓存项
    if val, ok := cache.Get[string]("key1"); ok {
        fmt.Println("获取到缓存值:", val)
    }

    // 也可以直接使用gvar的能力
    val, ok := cache.GetVal("key1")
    if ok {
        fmt.Println("获取到缓存值:", val.String())
    }
    
    // 删除缓存项
    cache.Delete("key1")
}
```

## 高级用法

### 自定义配置

```go
// 使用选项模式创建自定义缓存
cacheInstance, err := cache.NewLRUShardedCache(
    cache.WithCapacity(10000),                // 设置最大容量
    cache.WithDir("./my-cache"),              // 设置缓存目录
    cache.WithCleanupInterval(time.Hour),     // 设置清理间隔
)

// 或者初始化为默认的缓存实例 这样可以直接cache.Get[string]("key1") 来使用
cache.InitLRUCache(
    cache.WithCapacity(10000),                // 设置最大容量
    cache.WithDir("./my-cache"),              // 设置缓存目录
    cache.WithCleanupInterval(time.Hour),     // 设置清理间隔
)
```

### 使用自定义文件系统

```go
type MyFileSystem struct{}

func (fs *MyFileSystem) MkdirAll(path string, perm fs.FileMode) error { /* ... */ }
func (fs *MyFileSystem) ReadDir(name string) ([]fs.DirEntry, error) { /* ... */ }
func (fs *MyFileSystem) ReadFile(name string) ([]byte, error) { /* ... */ }
func (fs *MyFileSystem) Remove(name string) error { /* ... */ }
func (fs *MyFileSystem) WriteFile(name string, data []byte, perm fs.FileMode) error { /* ... */ }

// 使用自定义文件系统
cacheInstance, err := cache.NewLRUShardedCache(
    cache.WithFS(&MyFileSystem{}),
)
```

## API 文档

### 全局函数

- `InitLRUCache(opts ...Option)` - 初始化全局 LRU 缓存
- `Get[T any](key string) (T, bool)` - 获取指定类型的缓存值
- `Set(key string, data any, ttl ...int)` - 设置缓存项
- `Delete(key string)` - 删除缓存项
- `Keys() []string` - 获取所有缓存键

### 接口

#### Cache Interface

```go
type Cache interface {
    Get(key string) (*gvar.Var, bool)
    Set(key string, data any, ttl ...int)
    Delete(key string)
    Keys() []string
}
```

#### FileSystem Interface

```go
type FileSystem interface {
    MkdirAll(path string, perm fs.FileMode) error
    ReadDir(name string) ([]fs.DirEntry, error)
    ReadFile(name string) ([]byte, error)
    Remove(name string) error
    WriteFile(name string, data []byte, perm fs.FileMode) error
}
```

## 许可证

MIT