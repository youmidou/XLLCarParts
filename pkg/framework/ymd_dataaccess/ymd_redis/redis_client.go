package ymd_redis

import (
	"context"
	"errors"
	"fmt"
	"ricebean/pkg/logger"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisInfo 配置结构体（支持从配置文件/环境变量读取）
type RedisInfo struct {
	Addr            string        // 地址，如 "localhost:6379"
	Password        string        // 密码
	DB              int           // 数据库编号
	MaxRetries      int           // 最大重试次数
	PoolSize        int           // 连接池大小（默认 10）
	MinIdleConns    int           // 最小空闲连接数
	ConnMaxIdleTime time.Duration // 空闲连接超时时间
}

// NewRedisInfo 创建默认的Redis配置
func NewRedisInfo() *RedisInfo {
	return &RedisInfo{
		Addr:            "127.0.0.1:6379",
		Password:        "",
		DB:              0,
		MaxRetries:      3,
		PoolSize:        10,
		MinIdleConns:    5,
		ConnMaxIdleTime: 5 * time.Minute,
	}
}

// Validate 验证配置是否有效
func (r *RedisInfo) Validate() error {
	if r.Addr == "" {
		return errors.New("Redis地址不能为空")
	}
	if r.PoolSize <= 0 {
		return errors.New("连接池大小必须大于0")
	}
	if r.MinIdleConns < 0 {
		return errors.New("最小空闲连接数不能为负数")
	}
	if r.MaxRetries < 0 {
		return errors.New("最大重试次数不能为负数")
	}
	return nil
}

// RedisClient 封装后的客户端结构体
type RedisClient struct {
	info   *RedisInfo
	client *redis.Client
	ctx    context.Context // 全局上下文（可根据需求替换为局部上下文）

}

// IsConnected 检查Redis连接是否正常
func (t *RedisClient) IsConnected() bool {
	if t.client == nil {
		return false
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	return t.client.Ping(ctx).Err() == nil
}

// GetPoolStats 获取连接池统计信息
func (t *RedisClient) GetPoolStats() *redis.PoolStats {
	if t.client == nil {
		return nil
	}
	return t.client.PoolStats()
}

// FlushDB 清空当前数据库
func (t *RedisClient) FlushDB() error {
	return t.client.FlushDB(t.ctx).Err()
}

// FlushAll 清空所有数据库
func (t *RedisClient) FlushAll() error {
	return t.client.FlushAll(t.ctx).Err()
}

// NewRedisClient 创建 Redis 客户端实例
func NewRedisClient(info *RedisInfo) *RedisClient {
	t := &RedisClient{
		info: info,
		ctx:  context.Background(),
		//client: client,

	}
	return t
}
func (t *RedisClient) Connect() error {
	logger.Log.Infof("redis start connect ...")
	// 参数验证
	if t.info == nil {
		return errors.New("Redis配置信息不能为空")
	}
	//logger.Log.Info(fmt.Sprintf("redis info:%v ...", t.info))
	// 创建 Redis 客户端
	client := redis.NewClient(&redis.Options{
		Addr:            t.info.Addr,
		Password:        t.info.Password,
		DB:              t.info.DB,
		MaxRetries:      t.info.MaxRetries,
		PoolSize:        t.info.PoolSize,
		MinIdleConns:    t.info.MinIdleConns,
		ConnMaxIdleTime: t.info.ConnMaxIdleTime,
		// 添加连接超时配置
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	})

	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		client.Close() // 关闭失败的连接
		return fmt.Errorf("连接 Redis 失败 [%s]: %w", t.info.Addr, err)
	}

	// 使用配置验证方法
	if err := t.info.Validate(); err != nil {
		return fmt.Errorf("Redis配置验证失败: %w", err)
	}
	// 设置默认值
	if t.info.PoolSize <= 0 {
		t.info.PoolSize = 10
	}
	if t.info.MinIdleConns <= 0 {
		t.info.MinIdleConns = 5
	}
	if t.info.MaxRetries < 0 {
		t.info.MaxRetries = 3
	}
	if t.info.ConnMaxIdleTime <= 0 {
		t.info.ConnMaxIdleTime = 5 * time.Minute
	}

	t.client = client

	logger.Log.Infof(fmt.Sprintf("redis connection successful..."))
	return nil
}

// Close 关闭客户端连接
func (t *RedisClient) Close() error {
	return t.client.Close()
}

// ------------ 以下是常用操作封装 ------------

// 1. String 类型操作

// Set 设置字符串键值对（支持过期时间）
func (t *RedisClient) Set(key string, value interface{}, expiration time.Duration) error {
	return t.client.Set(t.ctx, key, value, expiration).Err()
}

// Get 获取字符串值
func (t *RedisClient) Get(key string) (string, error) {
	val, err := t.client.Get(t.ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", nil // 键不存在时返回空字符串和 nil（可根据需求调整）
	}
	return val, err
}

// Incr 自增（返回自增后的值）
func (t *RedisClient) Incr(key string) (int64, error) {
	return t.client.Incr(t.ctx, key).Result()
}

// 2. Hash 类型操作

// HSet 设置 Hash 字段（支持批量设置）
func (t *RedisClient) HSet(key string, fields map[string]interface{}) error {
	return t.client.HSet(t.ctx, key, fields).Err()
}

// HGet 获取 Hash 单个字段值
func (t *RedisClient) HGet(key, field string) (string, error) {
	val, err := t.client.HGet(t.ctx, key, field).Result()
	if errors.Is(err, redis.Nil) {
		return "", nil
	}
	return val, err
}

// HGetAll 获取 Hash 所有字段和值
func (t *RedisClient) HGetAll(key string) (map[string]string, error) {
	return t.client.HGetAll(t.ctx, key).Result()
}

// 3. List 类型操作

// LPush 从列表左侧添加元素
func (t *RedisClient) LPush(key string, values ...interface{}) (int64, error) {
	return t.client.LPush(t.ctx, key, values...).Result()
}

// LRange 获取列表指定范围的元素
func (t *RedisClient) LRange(key string, start, end int64) ([]string, error) {
	return t.client.LRange(t.ctx, key, start, end).Result()
}

// 4. Set 类型操作

// SAdd 向集合添加元素
func (t *RedisClient) SAdd(key string, members ...interface{}) (int64, error) {
	return t.client.SAdd(t.ctx, key, members...).Result()
}

// SMembers 获取集合所有元素
func (t *RedisClient) SMembers(key string) ([]string, error) {
	return t.client.SMembers(t.ctx, key).Result()
}

// 5. 通用操作

// Del 删除键
func (t *RedisClient) Del(keys ...string) (int64, error) {
	return t.client.Del(t.ctx, keys...).Result()
}

// Expire 设置键过期时间
func (t *RedisClient) Expire(key string, expiration time.Duration) error {
	return t.client.Expire(t.ctx, key, expiration).Err()
}

// Exists 判断键是否存在
func (t *RedisClient) Exists(keys ...string) (bool, error) {
	count, err := t.client.Exists(t.ctx, keys...).Result()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// 6. 事务操作封装（示例）
func (t *RedisClient) TxPipeline(cmds ...func(pipe redis.Pipeliner) error) error {
	pipe := t.client.Pipeline()
	for _, cmd := range cmds {
		if err := cmd(pipe); err != nil {
			return err
		}
	}
	_, err := pipe.Exec(t.ctx)
	return err
}

// 7. 获取原始 client（方便扩展未封装的操作）
func (t *RedisClient) GetRawClient() *redis.Client {
	return t.client
}

func (t *RedisClient) GetAddr() string {
	return t.info.Addr
}
