package cache_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/lfhy/cache"
)

func TestInitLRUCache(t *testing.T) {
	fmt.Println("初始化缓存")
	cache.InitLRUCache(cache.WithDir("./tmp"))
}

func TestCache(t *testing.T) {
	TestInitLRUCache(t)
	fmt.Println("设置string缓存")
	cache.Set("test", "haha")
	fmt.Println("获取string缓存")
	data, ok := cache.Get[string]("test")
	if !ok {
		fmt.Println("获取string缓存失败")
		t.Fail()
	} else {
		fmt.Println(data)
	}
	fmt.Println("设置int缓存")
	cache.Set("test1", 1)
	fmt.Println("获取int缓存")
	data2, ok := cache.Get[int]("test1")
	if !ok {
		fmt.Println("获取int缓存失败")
		t.Fail()
	} else {
		fmt.Println(data2)
	}
	fmt.Println("测试对象缓存")
	cache.Set("test2", map[string]string{"name": "haha"})
	data3, ok := cache.GetVal("test2")
	if !ok {
		fmt.Println("获取对象缓存失败")
		t.Fail()
	} else {
		fmt.Println(data3.Map())
	}
	fmt.Println("测试删除缓存")
	cache.Delete("test1")
	_, ok = cache.GetVal("test1")
	if ok {
		fmt.Println("删除缓存失败")
		t.Fail()
	} else {
		fmt.Println("删除缓存成功")
	}
	fmt.Println("测试超时缓存")
	cache.Set("test3", "haha", 1)
	data4, ok := cache.GetVal("test3")
	if !ok {
		fmt.Println("获取超时缓存失败")
		t.Fail()
	} else {
		fmt.Println(data4.String())
	}
	fmt.Println("等待超时")
	time.Sleep(time.Second * 2)
	_, ok = cache.GetVal("test3")
	if ok {
		fmt.Println("超时缓存清理失败")
		t.Fail()
	} else {
		fmt.Println("超时缓存清理成功")
	}
	keys := cache.Keys()
	fmt.Println("当前缓存key:", keys)
}

func TestKeys(t *testing.T) {
	TestInitLRUCache(t)
	keys := cache.Keys()
	fmt.Println("当前缓存key:", keys)
}
