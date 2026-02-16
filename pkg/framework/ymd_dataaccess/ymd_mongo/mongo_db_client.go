package ymd_mongo

import (
	"context"
	"fmt"
	"ricebean/pkg/logger"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoDBInfo 包含连接MongoDB所需的信息
type MongoDBInfo struct {
	Address  string `json:"address"`  // 格式: "host:port" 或 ["host1:port1", "host2:port2"]
	Root     string `json:"root"`     // 用户名
	Password string `json:"password"` // 密码
	Database string `json:"database"` // 数据库名称
}

// MongoDBConnection 包含MongoDB的客户端和数据库连接
type MongoDBConnection struct {
	client   *mongo.Client
	database *mongo.Database
	info     MongoDBInfo
}

// NewMongoDBClient 创建一个新的MongoDB客户端实例
func NewMongoDBClient(info MongoDBInfo) *MongoDBConnection {
	return &MongoDBConnection{
		info: info,
	}
}

// MongoDB连接
func (t *MongoDBConnection) Connect() error {
	logger.Log.Infof("MongoDB start connect ...")

	// 创建客户端选项
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 构建连接字符串
	uri := fmt.Sprintf("mongodb://%s:%s@%s/",
		t.info.Root, t.info.Password, t.info.Address)

	// 连接到MongoDB
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return fmt.Errorf("连接MongoDB失败: %v", err)
	}

	// 验证连接
	err = client.Ping(ctx, nil)
	if err != nil {
		return fmt.Errorf("验证MongoDB连接失败: %v", err)
	}

	t.client = client
	t.database = client.Database(t.info.Database)

	logger.Log.Infof(fmt.Sprintf("MongoDB connection successful..."))
	return nil
}

// GetClient 返回MongoDB客户端
func (t *MongoDBConnection) GetClient() *mongo.Client {
	return t.client
}

// GetDatabase 返回数据库实例
func (t *MongoDBConnection) GetDatabase() *mongo.Database {
	return t.database
}

// GetCollection 获取集合
func (t *MongoDBConnection) GetCollection(collectionName string) *mongo.Collection {
	return t.database.Collection(collectionName)
}

// Close 关闭MongoDB连接
func (t *MongoDBConnection) Close() error {
	if t.client == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return t.client.Disconnect(ctx)
}
