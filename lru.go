package cache

import (
	"container/list"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/gogf/gf/v2/container/gvar"
)

const (
	defaultDirPerm   = 0755          // 新建目录权限
	defaultFilePerm  = 0644          // 新建/覆盖文件权限
	defaultTTL       = 3600 * 24 * 7 // 默认7天缓存
	defaultCacheSize = 999999999
)

// cacheItem 表示缓存中的单项数据，包含了过期时间戳
type cacheItem struct {
	Key       string    `json:"key"`
	RAWKey    string    `json:"raw_key"`
	Value     string    `json:"value"`
	ExpiresAt time.Time `json:"expires_at"`
}

// LRUShardedCache 实现了带TTL功能和多文件持久化的LRU缓存系统
type LRUShardedCache struct {
	capacity        int                      // 最大容量限制
	list            *list.List               // 双向链表维护访问顺序
	index           map[string]*list.Element // Key -> List Element 映射以加速查找
	mutex           sync.RWMutex             // 并发控制
	dir             string                   // 存放所有缓存文件的本地路径
	ctx             context.Context          // 控制后台协程生命周期上下文
	cancelFunc      context.CancelFunc       // 取消后台协程的方法
	cleanupInterval time.Duration            // 定期间隔时间
	fs              FileSystem
}

// Option 函数配置器模式允许灵活设定各项参数
type Option func(*LRUShardedCache)

// WithCleanupInterval 设置清理协程间隔
func WithCleanupInterval(d time.Duration) Option {
	return func(s *LRUShardedCache) {
		s.cleanupInterval = d
	}
}

// WithCapacity 设定最大缓存容量
func WithCapacity(cap int) Option {
	return func(s *LRUShardedCache) {
		s.capacity = cap
	}
}

// WithDir 持久化目录
func WithDir(dir string) Option {
	return func(s *LRUShardedCache) {
		s.dir = dir
	}
}

// WithFS 文件系统
func WithFS(fs FileSystem) Option {
	return func(s *LRUShardedCache) {
		s.fs = fs
	}
}

func InitLRUCache(opts ...Option) {
	cache, _ = NewLRUShardedCache(opts...)
}

// NewLRUShardedCache 创建并返回指向LRUShardedCache实例的指针
// LRUSharedCache 分为内存层 持久化层
// 数据会先在内存层中进行检索，检索失败则去持久话层加载
// 会定期清理持久化层数据
func NewLRUShardedCache(opts ...Option) (*LRUShardedCache, error) {
	ctx, cancel := context.WithCancel(context.Background())
	shard := &LRUShardedCache{
		capacity:        defaultCacheSize,               // 默认极大容量以防溢出
		list:            list.New(),                     // 初始化链表为空
		index:           make(map[string]*list.Element), // 初始化哈希表
		dir:             filepath.Join(os.TempDir(), "lru-cache"),
		ctx:             ctx,
		cancelFunc:      cancel,
		cleanupInterval: time.Minute,
		fs:              &LocalFileSystem{},
	}
	// 应用用户自定义选项
	for _, opt := range opts {
		opt(shard)
	}
	// 若指定目录不存在就尝试建立之
	if err := shard.fs.MkdirAll(shard.dir, defaultDirPerm); err != nil {
		return nil, fmt.Errorf("创建缓存目录失败: %w", err)
	}
	if err := shard.loadFromDisk(ctx); err != nil { // 自动恢复旧态
		return nil, fmt.Errorf("加载已有缓存时出错: %w", err)
	}
	go shard.backgroundCleaner(ctx) // 启动过期检测线程

	return shard, nil
}

func (s *LRUShardedCache) keyToMD5(key string) string {
	hash := md5.New()
	hash.Write([]byte(key))
	return hex.EncodeToString(hash.Sum([]byte(nil)))
}

// Get 从缓存中获取对应键的值
func (s *LRUShardedCache) Get(key string) (*gvar.Var, bool) {
	key = s.keyToMD5(key)
	s.mutex.Lock()
	defer s.mutex.Unlock()
	elem, exists := s.index[key]
	if !exists {
		// 检查可能存在于磁盘但未被载入的情况
		if content, found := s.loadFromFile(key); found && !s.isExpired(content.ExpiresAt) {
			s.markAccessedUnsafe(key, content)
			return gvar.New(content.Value), true
		}
		return nil, false
	}

	item := elem.Value.(*cacheItem)
	if s.isExpired(item.ExpiresAt) {
		s.removeElementUnsafe(elem) // 已失效立即丢弃
		return nil, false
	}

	s.moveToFrontUnsafe(elem) // 更新热度
	s.persistItemUnsafe(key, item)
	return gvar.New(item.Value), true
}

// putNoOverwrite 内部插入/更新缓存项（假定已加锁）
func (s *LRUShardedCache) putUnsafe(key string, rawKey string, value any, ttl time.Duration) error {
	expiration := time.Now().Add(ttl)
	content := &cacheItem{Key: key, RAWKey: rawKey, Value: gvar.New(value).String(), ExpiresAt: expiration}

	if elem, exists := s.index[key]; exists {
		elem.Value = content
		s.moveToFrontUnsafe(elem)
	} else {
		// 容量受限处理
		for s.list.Len() >= s.capacity {
			backElem := s.list.Back()
			if backElem == nil {
				break
			}
			s.removeElementUnsafe(backElem)
		}
		newElem := s.list.PushFront(content)
		s.index[key] = newElem
	}

	return s.persistItemUnsafe(key, content)
}

func (s *LRUShardedCache) Set(key string, value any, ttl ...int) {
	s.Put(key, value, ttl...)
}

// Put 将新的键值对加入缓存集合内
func (s *LRUShardedCache) Put(key string, value any, ttl ...int) error {
	hashKey := s.keyToMD5(key)
	if len(ttl) == 0 {
		ttl = []int{defaultTTL}
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.putUnsafe(hashKey, key, value, time.Duration(ttl[0])*time.Second)
}

// Delete 删除特定 key 对应的数据并将其从存储移除
func (s *LRUShardedCache) Delete(key string) {
	key = s.keyToMD5(key)
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if elem, exists := s.index[key]; exists {
		s.removeElementUnsafe(elem)
	}
}

// Stats 提供关于当前缓存运行的统计信息
func (s *LRUShardedCache) Stats() (length, capacity int) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.list.Len(), s.capacity
}

// Close 终止后台协程并且刷新最后的状态至本地硬盘上留档
func (s *LRUShardedCache) Close() error {
	s.cancelFunc()
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return nil
}

/*
---------------------- 辅助内部函数 ----------------------
*/
// moveToFrontUnsafe 更新访问顺序无需再次上锁
func (s *LRUShardedCache) moveToFrontUnsafe(element *list.Element) {
	s.list.MoveToFront(element)
}

// persistItemUnsafe 把指定键的数据强制落盘
func (s *LRUShardedCache) persistItemUnsafe(key string, item *cacheItem) error {
	filePath := filepath.Join(s.dir, key)
	data, err := json.Marshal(item)
	if err != nil {
		return err
	}
	return s.fs.WriteFile(filePath, data, defaultFilePerm)
}

// loadFromFile 检测并反序列化来自本地某键专属文件内的缓存对象
func (s *LRUShardedCache) loadFromFile(key string) (*cacheItem, bool) {
	filePath := filepath.Join(s.dir, key)
	data, err := s.fs.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false
		}
		logln("打开缓存文件", filePath, "失败:", err)
		return nil, false
	}
	var item cacheItem
	err = json.Unmarshal(data, &item)
	if err != nil {
		logln("解析缓存文件", filePath, "失败:", err)
		return nil, false
	}
	return &item, true
}

// removeElementUnsafe 清理内存数据结构中的某个节点及其所属的物理磁盘副本
func (s *LRUShardedCache) removeElementUnsafe(element *list.Element) {
	key := element.Value.(*cacheItem).Key
	s.list.Remove(element)
	delete(s.index, key)

	filePath := filepath.Join(s.dir, key)
	if err := s.fs.Remove(filePath); err != nil && !os.IsNotExist(err) {
		logf("删除: %s, 失败: %s", filePath, err)
	}
}

// markAccessedUnsafe 用来注册一个新的热点数据进索引之中而不重新创建
func (s *LRUShardedCache) markAccessedUnsafe(key string, item *cacheItem) {
	if existingElem, exist := s.index[key]; exist {
		existingElem.Value = item // 允许内容替换
		s.moveToFrontUnsafe(existingElem)
	} else {
		newElem := s.list.PushFront(item)
		s.index[key] = newElem
	}
}

// loadFromDisk 在程序启动阶段通过读取磁盘中所有文件来重构缓存快照
func (s *LRUShardedCache) loadFromDisk(ctx context.Context) error {
	entries, err := s.fs.ReadDir(s.dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			name := entry.Name()
			fullPath := filepath.Join(s.dir, name)

			info, statErr := entry.Info()
			if statErr != nil || info.IsDir() {
				continue
			}

			var content cacheItem
			fileBytes, readFileErr := s.fs.ReadFile(fullPath)
			if readFileErr != nil {
				logf("读取: %s, 失败: %s", name, readFileErr)
				s.fs.Remove(fullPath) // 异常文件直接清掉即可
				continue
			}

			err := json.Unmarshal(fileBytes, &content)
			if err != nil {
				logf("解析: %s, 失败: %s", name, err)
				s.fs.Remove(fullPath)
				continue
			}

			if s.isExpired(content.ExpiresAt) {
				s.fs.Remove(fullPath) // 失效数据即刻擦除免污染缓存空间
				continue
			}

			// 加载合法热身项进入缓存管理队列便于快速命中
			if _, duplicate := s.index[name]; !duplicate {
				elem := s.list.PushFront(&content)
				s.index[name] = elem
			}
		}
	}
	return nil
}

// backgroundCleaner 循环检查缓存目录并淘汰超时缓存项
func (s *LRUShardedCache) backgroundCleaner(ctx context.Context) {
	ticker := time.NewTicker(s.cleanupInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			s.performFullGC(ctx)
		case <-ctx.Done():
			return
		}
	}
}

// performFullGC 执行一轮全盘垃圾回收过程遍历并删去过期缓存实体文件及其索引项
func (s *LRUShardedCache) performFullGC(ctx context.Context) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	type gcTask struct {
		key  string
		path string
	}

	filesToCheck := make([]gcTask, 0)

	// 预扫一遍收集候选名单提升锁外执行效率
	entries, scanErr := s.fs.ReadDir(s.dir)
	if scanErr != nil {
		logln("无法扫描缓存目录进行GC:", scanErr)
		return
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.Type().IsRegular() {
			fullPath := filepath.Join(s.dir, name)
			gcEntry := gcTask{name, fullPath}
			filesToCheck = append(filesToCheck, gcEntry)
		}
	}
	for _, f := range filesToCheck {
		select {
		case <-ctx.Done():
			return
		default:
			content := &cacheItem{}
			rawData, readErr := s.fs.ReadFile(f.path)
			if readErr != nil {
				logln("读取文件失败:", f.path, readErr)
				continue
			}

			if unmarshalErr := json.Unmarshal(rawData, content); unmarshalErr != nil {
				s.fs.Remove(f.path) // 错误文件干掉
				continue
			}

			if s.isExpired(content.ExpiresAt) {
				s.fs.Remove(f.path) // 磁盘文件物理清除
				if elem, exists := s.index[f.key]; exists {
					s.list.Remove(elem)
					delete(s.index, f.key) // 缓存索引亦要同步修正
				}
			}
		}
	}
}

// isExpired 判别某一时刻对象是否超过其生存寿命
func (s *LRUShardedCache) isExpired(expiresAt time.Time) bool {
	return time.Now().After(expiresAt)
}

// Keys 获取全部的环境列表顺路清理
func (s *LRUShardedCache) Keys() []string {
	var keys []string
	caches, err := s.fs.ReadDir(s.dir)
	if err != nil {
		return keys
	}
	for _, cache := range caches {
		if cache.IsDir() {
			continue
		}
		item, ok := s.loadFromFile(cache.Name())
		if !ok {
			continue
		}
		if s.isExpired(item.ExpiresAt) {
			// 过期需要清理
			s.Delete(item.RAWKey)
			continue
		}
		keys = append(keys, item.RAWKey)
	}
	return keys
}
