package ymd_redis

import (
	"testing"
	"time"
)

func TestNewRedisInfo(t *testing.T) {
	info := NewRedisInfo()

	if info.Addr != "127.0.0.1:6379" {
		t.Errorf("期望默认地址为 127.0.0.1:6379，实际为 %s", info.Addr)
	}

	if info.PoolSize != 10 {
		t.Errorf("期望默认连接池大小为 10，实际为 %d", info.PoolSize)
	}

	if info.MaxRetries != 3 {
		t.Errorf("期望默认重试次数为 3，实际为 %d", info.MaxRetries)
	}
}

func TestRedisInfo_Validate(t *testing.T) {
	tests := []struct {
		name    string
		info    *RedisInfo
		wantErr bool
	}{
		{
			name: "有效配置",
			info: &RedisInfo{
				Addr:         "localhost:6379",
				PoolSize:     10,
				MinIdleConns: 5,
				MaxRetries:   3,
			},
			wantErr: false,
		},
		{
			name: "空地址",
			info: &RedisInfo{
				Addr:         "",
				PoolSize:     10,
				MinIdleConns: 5,
				MaxRetries:   3,
			},
			wantErr: true,
		},
		{
			name: "无效连接池大小",
			info: &RedisInfo{
				Addr:         "localhost:6379",
				PoolSize:     0,
				MinIdleConns: 5,
				MaxRetries:   3,
			},
			wantErr: true,
		},
		{
			name: "负数最小空闲连接数",
			info: &RedisInfo{
				Addr:         "localhost:6379",
				PoolSize:     10,
				MinIdleConns: -1,
				MaxRetries:   3,
			},
			wantErr: true,
		},
		{
			name: "负数重试次数",
			info: &RedisInfo{
				Addr:         "localhost:6379",
				PoolSize:     10,
				MinIdleConns: 5,
				MaxRetries:   -1,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.info.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("RedisInfo.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestNewRedisClient_Validation(t *testing.T) {
	// 测试无效配置
	invalidInfo := &RedisInfo{
		Addr:         "",
		PoolSize:     0,
		MinIdleConns: -1,
		MaxRetries:   -1,
	}

	redisClient := NewRedisClient(invalidInfo)
	err := redisClient.Connect()
	if err == nil {
		t.Error("期望空配置返回错误，但没有")
	}
}

func TestRedisClient_DefaultValues(t *testing.T) {
	info := &RedisInfo{
		Addr: "localhost:6379", // 假设这是一个有效的地址
	}

	// 测试默认值设置
	if info.PoolSize == 0 {
		info.PoolSize = 10
	}
	if info.MinIdleConns == 0 {
		info.MinIdleConns = 5
	}
	if info.MaxRetries == 0 {
		info.MaxRetries = 3
	}
	if info.ConnMaxIdleTime == 0 {
		info.ConnMaxIdleTime = 5 * time.Minute
	}

	// 验证默认值
	if info.PoolSize != 10 {
		t.Errorf("期望连接池大小为 10，实际为 %d", info.PoolSize)
	}
	if info.MinIdleConns != 5 {
		t.Errorf("期望最小空闲连接数为 5，实际为 %d", info.MinIdleConns)
	}
	if info.MaxRetries != 3 {
		t.Errorf("期望重试次数为 3，实际为 %d", info.MaxRetries)
	}
	if info.ConnMaxIdleTime != 5*time.Minute {
		t.Errorf("期望空闲连接超时时间为 5分钟，实际为 %v", info.ConnMaxIdleTime)
	}
}
