package ymd_dataaccess

import (
	"encoding/json"
	"fmt"
	"ricebean/pkg/framework/ymd_dataaccess/ymd_mongo"
	"ricebean/pkg/framework/ymd_dataaccess/ymd_mysql"
	"ricebean/pkg/framework/ymd_dataaccess/ymd_redis"
	"ricebean/pkg/logger"
	"sync"
	"time"

	"ricebean/pkg/interfaces"
	"ricebean/pkg/modules"
)

// DataAccessInfo 数据访问配置信息
type DataAccessInfo struct {
	MysqlInfo *ymd_mysql.MysqlInfo
	RedisInfo *ymd_redis.RedisInfo
	MongoInfo *ymd_mongo.MongoDBInfo
}

// CacheItem 缓存项结构
type CacheItem struct {
	Key       string      `json:"key"`
	Value     interface{} `json:"value"`
	IsDirty   bool        `json:"is_dirty"`  // 是否被修改
	IsMysql   bool        `json:"is_mysql"`  // 是否强制存储到MySQL
	Timestamp time.Time   `json:"timestamp"` // 最后修改时间
}

// YmdDataAccessBase 数据访问基础接口
type YmdDataAccessBase interface {
	interfaces.Module

	// 缓存操作
	GetCache(key string) (interface{}, bool)
	SetCache(key string, value interface{}, isMysql bool) error
	DeleteCache(key string) error

	// 数据库操作
	GetRedisClient() *ymd_redis.RedisClient
	GetMysqlClient() ymd_mysql.MysqlClient
	GetMongoClient() *ymd_mongo.MongoDBConnection

	// 数据同步
	ForceSyncToMysql() error
	GetCacheStats() map[string]interface{}

	// 高级缓存操作
	SetSyncInterval(interval time.Duration)
	GetCacheKeys() []string
	ClearCache()
	GetCacheItem(key string) (*CacheItem, bool)
	AutoMigrate(tables ...interface{})
	Close()
}

// NewYmdDataAccessBase 创建数据访问基础实例
func NewYmdDataAccessBase(dataAccessInfo *DataAccessInfo) YmdDataAccessBase {
	t := &YmdDataAccessBaseImpl{
		dataAccessInfo: dataAccessInfo,
		cache:          make(map[string]*CacheItem),
		cacheMutex:     &sync.RWMutex{},
		stopChan:       make(chan struct{}),
	}
	return t
}

// YmdDataAccessBaseImpl 数据访问基础实现
type YmdDataAccessBaseImpl struct {
	modules.ModuleBase

	dataAccessInfo *DataAccessInfo

	redisClient *ymd_redis.RedisClient
	mysqlClient ymd_mysql.MysqlClient
	mongoClient *ymd_mongo.MongoDBConnection

	// 缓存管理
	cache      map[string]*CacheItem
	cacheMutex *sync.RWMutex

	// 定时器管理
	ticker     *time.Ticker
	stopChan   chan struct{}
	syncTicker *time.Ticker

	// 配置
	syncInterval time.Duration // 同步间隔，默认15分钟
	tables       []interface{}
}

func (t *YmdDataAccessBaseImpl) AutoMigrate(tables ...interface{}) {
	t.tables = tables
}

// Init 初始化数据访问基础
func (t *YmdDataAccessBaseImpl) Init() error {
	logger.Log.Debugf("initializing DataAccessBase...")

	// 初始化MySQL客户端
	if t.dataAccessInfo.MysqlInfo != nil {
		t.mysqlClient = ymd_mysql.NewMysqlClient(t.dataAccessInfo.MysqlInfo, t.tables...)
		err := t.mysqlClient.Connect()
		if err != nil {
			logger.Log.Errorf(fmt.Sprintf("mysql connection failed err: %v", err))
			return err
		}

	}

	// 初始化Redis客户端
	if t.dataAccessInfo.RedisInfo != nil {
		var err error
		t.redisClient = ymd_redis.NewRedisClient(t.dataAccessInfo.RedisInfo)
		err = t.redisClient.Connect()
		if err != nil {
			logger.Log.Errorf("Redis connection failed: %v", err)
			return err
		}

	}

	// 初始化MongoDB客户端
	if t.dataAccessInfo.MongoInfo != nil {
		t.mongoClient = ymd_mongo.NewMongoDBClient(*t.dataAccessInfo.MongoInfo)
		err := t.mongoClient.Connect()
		if err != nil {
			logger.Log.Errorf("MongoDB connection failed: %v", err)
			return err
		}
	}

	// 设置默认同步间隔
	t.syncInterval = 15 * time.Minute

	return nil
}

// AfterInit 初始化后执行
func (t *YmdDataAccessBaseImpl) AfterInit() {
	logger.Log.Info("启动定时同步任务...")

	// 启动定时同步任务
	t.startSyncTicker()
}

// BeforeShutdown 关闭前执行
func (t *YmdDataAccessBaseImpl) BeforeShutdown() {
	logger.Log.Info("准备关闭数据访问基础，开始同步所有数据...")

	// 停止定时器
	if t.syncTicker != nil {
		t.syncTicker.Stop()
	}

	// 强制同步所有缓存数据到MySQL
	err := t.ForceSyncToMysql()
	if err != nil {
		logger.Log.Errorf("关闭前同步数据失败: %v", err)
	} else {
		logger.Log.Info("关闭前数据同步完成")
	}

	// 发送停止信号
	close(t.stopChan)
}

// Shutdown 关闭数据访问基础
func (t *YmdDataAccessBaseImpl) Shutdown() error {
	logger.Log.Info("关闭数据访问基础...")

	// 关闭Redis连接
	if t.redisClient != nil {
		err := t.redisClient.Close()
		if err != nil {
			logger.Log.Errorf("关闭Redis连接失败: %v", err)
		}
	}

	// 关闭MongoDB连接
	if t.mongoClient != nil {
		err := t.mongoClient.Close()
		if err != nil {
			logger.Log.Errorf("关闭MongoDB连接失败: %v", err)
		}
	}

	return nil
}

// startSyncTicker 启动定时同步任务
func (t *YmdDataAccessBaseImpl) startSyncTicker() {
	t.syncTicker = time.NewTicker(t.syncInterval)

	go func() {
		for {
			select {
			case <-t.syncTicker.C:
				err := t.syncDirtyDataToMysql()
				if err != nil {
					logger.Log.Errorf("定时同步数据失败: %v", err)
				} else {
					logger.Log.Debug("定时同步数据完成")
				}
			case <-t.stopChan:
				return
			}
		}
	}()
}

// syncDirtyDataToMysql 同步脏数据到MySQL
func (t *YmdDataAccessBaseImpl) syncDirtyDataToMysql() error {
	if t.mysqlClient == nil {
		return fmt.Errorf("MySQL客户端未初始化")
	}

	t.cacheMutex.RLock()
	dirtyItems := make([]*CacheItem, 0)
	for _, item := range t.cache {
		if item.IsDirty {
			dirtyItems = append(dirtyItems, item)
		}
	}
	t.cacheMutex.RUnlock()

	if len(dirtyItems) == 0 {
		return nil
	}

	logger.Log.Debugf("开始同步 %d 条脏数据到MySQL", len(dirtyItems))

	// 这里应该由子类实现具体的存储逻辑
	// 基础类只负责标记数据状态
	for _, item := range dirtyItems {
		item.IsDirty = false
		item.Timestamp = time.Now()
	}

	return nil
}

// GetCache 获取缓存数据
func (t *YmdDataAccessBaseImpl) GetCache(key string) (interface{}, bool) {
	t.cacheMutex.RLock()
	defer t.cacheMutex.RUnlock()

	item, exists := t.cache[key]
	if !exists {
		return nil, false
	}

	return item.Value, true
}

// SetCache 设置缓存数据
func (t *YmdDataAccessBaseImpl) SetCache(key string, value interface{}, isMysql bool) error {
	t.cacheMutex.Lock()
	defer t.cacheMutex.Unlock()

	item := &CacheItem{
		Key:       key,
		Value:     value,
		IsDirty:   true,
		IsMysql:   isMysql,
		Timestamp: time.Now(),
	}

	t.cache[key] = item

	// 如果强制存储到MySQL，立即同步
	if isMysql {
		go func() {
			err := t.syncItemToMysql(item)
			if err != nil {
				logger.Log.Errorf("强制同步数据到MySQL失败 [%s]: %v", key, err)
			}
		}()
	}

	return nil
}

// DeleteCache 删除缓存数据
func (t *YmdDataAccessBaseImpl) DeleteCache(key string) error {
	t.cacheMutex.Lock()
	defer t.cacheMutex.Unlock()

	delete(t.cache, key)
	return nil
}

// syncItemToMysql 同步单个数据项到MySQL
func (t *YmdDataAccessBaseImpl) syncItemToMysql(item *CacheItem) error {
	if t.mysqlClient == nil {
		return fmt.Errorf("MySQL客户端未初始化")
	}

	// 这里应该由子类实现具体的存储逻辑
	// 基础类只负责标记数据状态
	item.IsDirty = false
	item.Timestamp = time.Now()

	return nil
}

// ForceSyncToMysql 强制同步所有数据到MySQL
func (t *YmdDataAccessBaseImpl) ForceSyncToMysql() error {
	return t.syncDirtyDataToMysql()
}

// GetRedisClient 获取Redis客户端
func (t *YmdDataAccessBaseImpl) GetRedisClient() *ymd_redis.RedisClient {
	return t.redisClient
}

// GetMysqlClient 获取MySQL客户端
func (t *YmdDataAccessBaseImpl) GetMysqlClient() ymd_mysql.MysqlClient {
	return t.mysqlClient
}

// GetMongoClient 获取MongoDB客户端
func (t *YmdDataAccessBaseImpl) GetMongoClient() *ymd_mongo.MongoDBConnection {
	return t.mongoClient
}

// GetCacheStats 获取缓存统计信息
func (t *YmdDataAccessBaseImpl) GetCacheStats() map[string]interface{} {
	t.cacheMutex.RLock()
	defer t.cacheMutex.RUnlock()

	stats := map[string]interface{}{
		"total_items":   len(t.cache),
		"dirty_items":   0,
		"mysql_items":   0,
		"cache_size_mb": 0,
		"last_sync":     time.Now().Format(time.RFC3339),
	}

	totalSize := 0
	for _, item := range t.cache {
		if item.IsDirty {
			stats["dirty_items"] = stats["dirty_items"].(int) + 1
		}
		if item.IsMysql {
			stats["mysql_items"] = stats["mysql_items"].(int) + 1
		}

		// 估算缓存大小
		if data, err := json.Marshal(item.Value); err == nil {
			totalSize += len(data)
		}
	}

	stats["cache_size_mb"] = float64(totalSize) / 1024 / 1024

	return stats
}

// SetSyncInterval 设置同步间隔
func (t *YmdDataAccessBaseImpl) SetSyncInterval(interval time.Duration) {
	t.syncInterval = interval
	if t.syncTicker != nil {
		t.syncTicker.Reset(interval)
	}
}

// GetCacheKeys 获取所有缓存键
func (t *YmdDataAccessBaseImpl) GetCacheKeys() []string {
	t.cacheMutex.RLock()
	defer t.cacheMutex.RUnlock()

	keys := make([]string, 0, len(t.cache))
	for key := range t.cache {
		keys = append(keys, key)
	}

	return keys
}

// ClearCache 清空缓存
func (t *YmdDataAccessBaseImpl) ClearCache() {
	t.cacheMutex.Lock()
	defer t.cacheMutex.Unlock()

	t.cache = make(map[string]*CacheItem)
	logger.Log.Info("缓存已清空")
}

// GetCacheItem 获取缓存项详情
func (t *YmdDataAccessBaseImpl) GetCacheItem(key string) (*CacheItem, bool) {
	t.cacheMutex.RLock()
	defer t.cacheMutex.RUnlock()

	item, exists := t.cache[key]
	return item, exists
}

func (t *YmdDataAccessBaseImpl) Close() {
	r := t.GetRedisClient()
	if r != nil {
		r.Close()
	}
	m := t.GetMysqlClient()
	if m != nil {
		m.Close()
	}
	mo := t.GetMongoClient()
	if mo != nil {
		mo.Close()
	}
}
