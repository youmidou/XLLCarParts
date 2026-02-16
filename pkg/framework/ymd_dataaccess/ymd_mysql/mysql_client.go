package ymd_mysql

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"ricebean/pkg/logger"
	"sync"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// 定义错误类型
var (
	ErrConnectionFailed     = errors.New("MySQL连接失败")
	ErrDatabaseCreateFailed = errors.New("数据库创建失败")
	ErrNotConnected         = errors.New("MySQL未连接")
	ErrConnectionTimeout    = errors.New("MySQL连接超时")
	ErrInvalidConfig        = errors.New("MySQL配置无效")
)

type MysqlInfo struct {
	Address  string `json:"address"`
	Root     string `json:"root"`
	Password string `json:"password"`
	Database string `json:"database"`

	// 连接池配置
	MaxOpenConns    int           `json:"max_open_conns"`     // 最大打开连接数
	MaxIdleConns    int           `json:"max_idle_conns"`     // 最大空闲连接数
	ConnMaxLifetime time.Duration `json:"conn_max_lifetime"`  // 连接最大生命周期
	ConnMaxIdleTime time.Duration `json:"conn_max_idle_time"` // 连接最大空闲时间

	// 重连配置
	MaxRetries     int           `json:"max_retries"`     // 最大重试次数
	RetryInterval  time.Duration `json:"retry_interval"`  // 重试间隔
	ConnectTimeout time.Duration `json:"connect_timeout"` // 连接超时时间

	// 日志：false=仅打印报错，true=打印 SQL+报错（默认仅报错）
	LogSQL bool `json:"log_sql"`
}

func NewMysqlInfo() *MysqlInfo {
	return &MysqlInfo{
		Address:         "127.0.0.1:3306",
		Root:            "root",
		Password:        "12345678",
		Database:        "test",
		MaxOpenConns:    100,
		MaxIdleConns:    10,
		ConnMaxLifetime: 5 * time.Minute,
		ConnMaxIdleTime: 1 * time.Minute,
		MaxRetries:      3,
		RetryInterval:   5 * time.Second,
		ConnectTimeout:  10 * time.Second,
	}
}

type MysqlClient interface {
	// 基础操作
	GetDBSession() (*gorm.DB, error)
	GetDB() (*gorm.DB, error)
	//GetSQLDB() (*sql.DB, error)

	// 连接管理
	Connect() error
	Disconnect() error
	Reconnect() error
	IsConnected() bool

	// 状态监控
	Stats() (*sql.DBStats, error)
	HealthCheck() error

	// 数据库操作
	CreateDatabaseIfNotExists() error
	ExecSQL(sql string, args ...interface{}) error
	Close() error
}

type MysqlClientImpl struct {
	info      *MysqlInfo
	dsn       string
	db        *gorm.DB
	sqlDB     *sql.DB
	mu        sync.RWMutex
	connected bool
	stopChan  chan struct{}

	// 重连相关
	reconnectTicker *time.Ticker
	lastError       error
	tables          []interface{}
}

func NewMysqlClient(info *MysqlInfo, tables ...interface{}) *MysqlClientImpl {
	if info == nil {
		info = NewMysqlInfo()
	}

	client := &MysqlClientImpl{
		info:      info,
		stopChan:  make(chan struct{}),
		connected: false,

		tables: tables,
	}

	return client
}

// Connect 连接到MySQL数据库
func (t *MysqlClientImpl) Connect() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.connected && t.db != nil {
		return nil
	}

	logger.Log.Infof("mysql start connect ...")

	// 验证配置
	if err := t.validateConfig(); err != nil {
		t.lastError = err
		return fmt.Errorf("mysql Info verify failed: %w", err)
	}

	// 尝试连接
	if err := t.connectWithRetry(); err != nil {
		t.lastError = err
		return fmt.Errorf("mysql 连接失败: %w", err)
	}

	t.lastError = nil
	logger.Log.Infof("mysql connection successful...")

	// 启动健康检查
	go t.startHealthCheck()

	return nil
}

// connectWithRetry 带重试的连接逻辑
func (t *MysqlClientImpl) connectWithRetry() error {
	var lastErr error

	for i := 0; i <= t.info.MaxRetries; i++ {
		if i > 0 {
			logger.Log.Infof("第 %d 次重试连接MySQL...", i)
			time.Sleep(t.info.RetryInterval)
		}

		if err := t.attemptConnection(); err != nil {
			lastErr = err
			logger.Log.Warnf("连接尝试 %d 失败: %v", i+1, err)
			continue
		}
		//logger.Log.Debugf("mysql连接成功，尝试次数: %d", i+1)
		return nil
	}

	return fmt.Errorf("连接失败，已重试 %d 次: %w", t.info.MaxRetries, lastErr)
}

// attemptConnection 尝试建立连接
func (t *MysqlClientImpl) attemptConnection() error {
	// 构建DSN（不指定数据库）
	dsnNoDB := fmt.Sprintf("%s:%s@tcp(%s)/?charset=utf8mb4&parseTime=True&loc=Local&timeout=%ds",
		t.info.Root, t.info.Password, t.info.Address, int(t.info.ConnectTimeout.Seconds()))

	// 先连接到MySQL服务器（不指定数据库）
	sqlDB, err := sql.Open("mysql", dsnNoDB)
	if err != nil {
		return fmt.Errorf("无法打开MySQL连接: %w", err)
	}
	defer sqlDB.Close()

	// 测试连接
	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("无法ping通MySQL: %w", err)
	}

	// 先创建数据库（如果不存在）
	if err := t.createDatabaseIfNotExists(sqlDB); err != nil {
		return fmt.Errorf("创建数据库失败: %w", err)
	}

	// 构建带数据库名的DSN
	t.dsn = fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local&timeout=%ds",
		t.info.Root, t.info.Password, t.info.Address, t.info.Database, int(t.info.ConnectTimeout.Seconds()))

	// 日志：LogSQL 为 false 时仅打印报错，为 true 时打印 SQL+报错
	logLevel := gormlogger.Error
	if t.info.LogSQL {
		logLevel = gormlogger.Info
	}
	gormLogger := gormlogger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		gormlogger.Config{
			IgnoreRecordNotFoundError: true,
			LogLevel:                  logLevel,
		},
	)
	db, err := gorm.Open(mysql.Open(t.dsn), &gorm.Config{Logger: gormLogger})
	if err != nil {
		return fmt.Errorf("无法连接到数据库 %s: %w", t.info.Database, err)
	}

	t.db = db

	// 获取底层sql.DB
	sqlDB2, err := t.db.DB()
	if err != nil {
		return fmt.Errorf("无法获取底层DB实例: %w", err)
	}

	t.sqlDB = sqlDB2

	// 配置连接池
	if err := t.configureConnectionPool(); err != nil {
		return fmt.Errorf("配置连接池失败: %w", err)
	}

	//------注入表----------
	if len(t.tables) > 0 {
		if err := t.db.AutoMigrate(t.tables...); err != nil {
			return fmt.Errorf("mysql表结构迁移失败: %w", err)
		}
		//logger.Log.Info("mysql表结构迁移完成")
	}
	//----------------

	// 设置连接状态
	t.connected = true

	return nil
}

// createDatabaseIfNotExists 创建数据库（如果不存在）
func (t *MysqlClientImpl) createDatabaseIfNotExists(sqlDB *sql.DB) error {
	// 创建数据库
	createSQL := fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci", t.info.Database)
	if _, err := sqlDB.Exec(createSQL); err != nil {
		return fmt.Errorf("mysql 创建数据库失败: %w", err)
	}
	//logger.Log.Infof("mysql:database = %s 创建成功或已存在", t.info.Database)
	return nil
}

// configureConnectionPool 配置连接池
func (t *MysqlClientImpl) configureConnectionPool() error {
	if t.sqlDB == nil {
		return ErrNotConnected
	}

	// 设置连接池参数
	t.sqlDB.SetMaxOpenConns(t.info.MaxOpenConns)
	t.sqlDB.SetMaxIdleConns(t.info.MaxIdleConns)
	t.sqlDB.SetConnMaxLifetime(t.info.ConnMaxLifetime)
	t.sqlDB.SetConnMaxIdleTime(t.info.ConnMaxIdleTime)

	//logger.Log.Debugf("mysql连接池配置完成: MaxOpen=%d, MaxIdle=%d, MaxLifetime=%v, MaxIdleTime=%v",
	//	t.info.MaxOpenConns, t.info.MaxIdleConns, t.info.ConnMaxLifetime, t.info.ConnMaxIdleTime)

	return nil
}

// validateConfig 验证配置
func (t *MysqlClientImpl) validateConfig() error {
	if t.info == nil {
		return ErrInvalidConfig
	}

	if t.info.Address == "" {
		return fmt.Errorf("%w: 地址不能为空", ErrInvalidConfig)
	}

	if t.info.Root == "" {
		return fmt.Errorf("%w: 用户名不能为空", ErrInvalidConfig)
	}

	if t.info.Database == "" {
		return fmt.Errorf("%w: 数据库名不能为空", ErrInvalidConfig)
	}

	// 设置默认值
	if t.info.MaxOpenConns <= 0 {
		t.info.MaxOpenConns = 100
	}
	if t.info.MaxIdleConns <= 0 {
		t.info.MaxIdleConns = 10
	}
	if t.info.ConnMaxLifetime <= 0 {
		t.info.ConnMaxLifetime = 5 * time.Minute
	}
	if t.info.ConnMaxIdleTime <= 0 {
		t.info.ConnMaxIdleTime = 1 * time.Minute
	}
	if t.info.MaxRetries < 0 {
		t.info.MaxRetries = 3
	}
	if t.info.RetryInterval <= 0 {
		t.info.RetryInterval = 5 * time.Second
	}
	if t.info.ConnectTimeout <= 0 {
		t.info.ConnectTimeout = 10 * time.Second
	}

	return nil
}

// CreateDatabaseIfNotExists 创建数据库（如果不存在）
func (t *MysqlClientImpl) CreateDatabaseIfNotExists() error {
	// 构建不包含数据库名的DSN
	dsnNoDB := fmt.Sprintf("%s:%s@tcp(%s)/?charset=utf8mb4&parseTime=True&loc=Local&timeout=%ds",
		t.info.Root, t.info.Password, t.info.Address, int(t.info.ConnectTimeout.Seconds()))

	// 连接到MySQL服务器（不指定数据库）
	sqlDB, err := sql.Open("mysql", dsnNoDB)
	if err != nil {
		return fmt.Errorf("无法打开MySQL连接: %w", err)
	}
	defer sqlDB.Close()

	// 测试连接
	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("无法ping通MySQL: %w", err)
	}

	// 创建数据库
	createSQL := fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci", t.info.Database)
	if _, err := sqlDB.Exec(createSQL); err != nil {
		return fmt.Errorf("创建数据库失败: %w", err)
	}

	logger.Log.Infof("数据库 %s 创建成功或已存在", t.info.Database)
	return nil
}

// GetDBSession 获取数据库会话
func (t *MysqlClientImpl) GetDBSession() (*gorm.DB, error) {
	if !t.IsConnected() {
		return nil, ErrNotConnected
	}

	return t.db.Session(&gorm.Session{}), nil
}

// GetDB 获取GORM数据库实例
func (t *MysqlClientImpl) GetDB() (*gorm.DB, error) {
	if !t.IsConnected() {
		return nil, ErrNotConnected
	}

	return t.db, nil
}

/*
// GetSQLDB 获取底层sql.DB实例
func (t *MysqlClientImpl) GetSQLDB() (*sql.DB, error) {
	if !t.IsConnected() {
		return nil, ErrNotConnected
	}

	return t.sqlDB, nil
}
*/

// IsConnected 检查是否已连接
func (t *MysqlClientImpl) IsConnected() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.connected && t.db != nil && t.sqlDB != nil
}

// Disconnect 断开连接
func (t *MysqlClientImpl) Disconnect() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.connected {
		return nil
	}

	// 停止健康检查
	close(t.stopChan)

	// 关闭连接
	if t.sqlDB != nil {
		if err := t.sqlDB.Close(); err != nil {
			logger.Log.Warnf("关闭MySQL连接时出错: %v", err)
		}
	}

	t.connected = false
	t.db = nil
	t.sqlDB = nil
	logger.Log.Info("MySQL连接已断开")

	return nil
}

// Reconnect 重新连接
func (t *MysqlClientImpl) Reconnect() error {
	logger.Log.Info("正在重新连接MySQL...")

	// 先断开现有连接
	if err := t.Disconnect(); err != nil {
		logger.Log.Warnf("断开现有连接时出错: %v", err)
	}

	// 重新创建stopChan
	t.stopChan = make(chan struct{})

	// 重新连接
	return t.Connect()
}

// startHealthCheck 启动健康检查
func (t *MysqlClientImpl) startHealthCheck() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := t.HealthCheck(); err != nil {
				logger.Log.Warnf("MySQL健康检查失败: %v", err)
				// 尝试重连
				if err := t.Reconnect(); err != nil {
					logger.Log.Errorf("MySQL重连失败: %v", err)
				}
			}
		case <-t.stopChan:
			return
		}
	}
}

// HealthCheck 健康检查
func (t *MysqlClientImpl) HealthCheck() error {
	if !t.IsConnected() {
		return ErrNotConnected
	}

	// 执行简单的ping操作
	if err := t.sqlDB.Ping(); err != nil {
		return fmt.Errorf("ping失败: %w", err)
	}

	return nil
}

// Stats 获取连接池统计信息
func (t *MysqlClientImpl) Stats() (*sql.DBStats, error) {
	if !t.IsConnected() {
		return nil, ErrNotConnected
	}

	stats := t.sqlDB.Stats()
	return &stats, nil
}

// ExecSQL 执行原生SQL
func (t *MysqlClientImpl) ExecSQL(sql string, args ...interface{}) error {
	if !t.IsConnected() {
		return ErrNotConnected
	}

	if err := t.db.Exec(sql, args...).Error; err != nil {
		return fmt.Errorf("执行SQL失败: %w", err)
	}

	return nil
}

// GetLastError 获取最后一次错误
func (t *MysqlClientImpl) GetLastError() error {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lastError
}

// Close 关闭客户端（实现io.Closer接口）
func (t *MysqlClientImpl) Close() error {
	return t.Disconnect()
}
