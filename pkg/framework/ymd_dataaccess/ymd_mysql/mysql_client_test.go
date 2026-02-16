package ymd_mysql

import (
	"fmt"
	"log"
	"os"
	"ricebean/examples/LoginGatewayServer/login_modules/login_dataaccess/dbtable"
	"testing"
	"time"

	"gorm.io/gorm"
)

// 测试用的MySQL配置
var testConfig = &MysqlInfo{
	Address:         "127.0.0.1:3306",
	Root:            "root",
	Password:        "12345678",
	Database:        "test_ricebean",
	MaxOpenConns:    10,
	MaxIdleConns:    5,
	ConnMaxLifetime: 2 * time.Minute,
	ConnMaxIdleTime: 30 * time.Second,
	MaxRetries:      3,
	RetryInterval:   1 * time.Second,
	ConnectTimeout:  5 * time.Second,
}

// 测试用的用户数据
var testUsers = []dbtable.DBUser{
	{
		DeviceId:      "test_device_001",
		FacebookId:    "fb_001",
		Player1:       "player1_name",
		Player2:       "player2_name",
		Player3:       "player3_name",
		PurchaseCount: 5,
		TotalPurchase: 1000,
		DeviceModel:   "iPhone 15",
		SysVersion:    "iOS 17.0",
	},
	{
		DeviceId:      "test_device_002",
		FacebookId:    "fb_002",
		Player1:       "player4_name",
		Player2:       "player5_name",
		PurchaseCount: 3,
		TotalPurchase: 500,
		DeviceModel:   "Samsung Galaxy",
		SysVersion:    "Android 14",
	},
}

// TestMysqlClientBasicUsage 演示MysqlClient的基本使用方法
func TestMysqlClientBasicUsage(t *testing.T) {
	// 跳过集成测试，除非设置了环境变量
	if os.Getenv("RUN_MYSQL_TESTS") != "1" {
		t.Skip("跳过MySQL集成测试，设置RUN_MYSQL_TESTS=1来运行")
	}

	// 1. 创建客户端实例
	client := NewMysqlClient(testConfig)
	defer client.Close()

	// 2. 连接到数据库
	t.Log("正在连接MySQL数据库...")
	if err := client.Connect(); err != nil {
		t.Fatalf("连接失败: %v", err)
	}
	t.Log("MySQL连接成功")

	// 3. 检查连接状态
	if !client.IsConnected() {
		t.Fatal("客户端应该已连接")
	}

	// 4. 获取数据库会话
	db, err := client.GetDBSession()
	if err != nil {
		t.Fatalf("获取数据库会话失败: %v", err)
	}

	// 5. 执行CRUD操作
	testCRUDOperations(t, db)

	// 6. 测试连接池统计
	testConnectionPoolStats(t, client)

	// 7. 测试健康检查
	testHealthCheck(t, client)

	// 8. 测试原生SQL执行
	testRawSQLExecution(t, client)

	// 9. 断开连接
	if err := client.Disconnect(); err != nil {
		t.Fatalf("断开连接失败: %v", err)
	}
	t.Log("MySQL连接已断开")
}

// testCRUDOperations 测试CRUD操作
func testCRUDOperations(t *testing.T, db *gorm.DB) {
	t.Log("开始测试CRUD操作...")

	// 清理测试数据
	db.Where("device_id LIKE ?", "test_device_%").Delete(&dbtable.DBUser{})

	// 创建用户
	for _, user := range testUsers {
		if err := db.Create(&user).Error; err != nil {
			t.Fatalf("创建用户失败: %v", err)
		}
		t.Logf("创建用户成功: DeviceId=%s", user.DeviceId)
	}

	// 查询用户
	var users []dbtable.DBUser
	if err := db.Where("device_id LIKE ?", "test_device_%").Find(&users).Error; err != nil {
		t.Fatalf("查询用户失败: %v", err)
	}
	t.Logf("查询到 %d 个测试用户", len(users))

	// 更新用户
	if err := db.Model(&dbtable.DBUser{}).
		Where("device_id = ?", "test_device_001").
		Update("purchase_count", 10).Error; err != nil {
		t.Fatalf("更新用户失败: %v", err)
	}
	t.Log("更新用户成功")

	// 验证更新
	var updatedUser dbtable.DBUser
	if err := db.Where("device_id = ?", "test_device_001").First(&updatedUser).Error; err != nil {
		t.Fatalf("查询更新后的用户失败: %v", err)
	}
	if updatedUser.PurchaseCount != 10 {
		t.Errorf("期望PurchaseCount为10，实际为%d", updatedUser.PurchaseCount)
	}

	// 删除测试用户
	if err := db.Where("device_id LIKE ?", "test_device_%").Delete(&dbtable.DBUser{}).Error; err != nil {
		t.Fatalf("删除测试用户失败: %v", err)
	}
	t.Log("删除测试用户成功")

	t.Log("CRUD操作测试完成")
}

// testConnectionPoolStats 测试连接池统计
func testConnectionPoolStats(t *testing.T, client *MysqlClientImpl) {
	t.Log("开始测试连接池统计...")

	stats, err := client.Stats()
	if err != nil {
		t.Fatalf("获取连接池统计失败: %v", err)
	}

	t.Logf("连接池统计:")
	t.Logf("  最大打开连接数: %d", stats.MaxOpenConnections)
	t.Logf("  当前打开连接数: %d", stats.OpenConnections)
	t.Logf("  当前使用中连接数: %d", stats.InUse)
	t.Logf("  当前空闲连接数: %d", stats.Idle)
	t.Logf("  等待连接数: %d", stats.WaitCount)
	t.Logf("  等待时间: %v", stats.WaitDuration)
	t.Logf("  最大空闲时间: %v", stats.MaxIdleClosed)
	t.Logf("  最大生命周期关闭: %v", stats.MaxLifetimeClosed)
}

// testHealthCheck 测试健康检查
func testHealthCheck(t *testing.T, client *MysqlClientImpl) {
	t.Log("开始测试健康检查...")

	if err := client.HealthCheck(); err != nil {
		t.Fatalf("健康检查失败: %v", err)
	}
	t.Log("健康检查通过")
}

// testRawSQLExecution 测试原生SQL执行
func testRawSQLExecution(t *testing.T, client *MysqlClientImpl) {
	t.Log("开始测试原生SQL执行...")

	// 创建测试表
	createTableSQL := `
		CREATE TABLE IF NOT EXISTS test_table (
			id INT AUTO_INCREMENT PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`

	if err := client.ExecSQL(createTableSQL); err != nil {
		t.Fatalf("创建测试表失败: %v", err)
	}
	t.Log("创建测试表成功")

	// 插入数据
	insertSQL := "INSERT INTO test_table (name) VALUES (?)"
	if err := client.ExecSQL(insertSQL, "测试数据1"); err != nil {
		t.Fatalf("插入数据失败: %v", err)
	}
	if err := client.ExecSQL(insertSQL, "测试数据2"); err != nil {
		t.Fatalf("插入数据失败: %v", err)
	}
	t.Log("插入测试数据成功")

	// 删除测试表
	dropTableSQL := "DROP TABLE IF EXISTS test_table"
	if err := client.ExecSQL(dropTableSQL); err != nil {
		t.Fatalf("删除测试表失败: %v", err)
	}
	t.Log("删除测试表成功")

	t.Log("原生SQL执行测试完成")
}

// TestMysqlClientReconnection 测试重连功能
func TestMysqlClientReconnection(t *testing.T) {
	if os.Getenv("RUN_MYSQL_TESTS") != "1" {
		t.Skip("跳过MySQL集成测试，设置RUN_MYSQL_TESTS=1来运行")
	}

	client := NewMysqlClient(testConfig)
	defer client.Close()

	// 首次连接
	if err := client.Connect(); err != nil {
		t.Fatalf("首次连接失败: %v", err)
	}

	// 测试重连
	if err := client.Reconnect(); err != nil {
		t.Fatalf("重连失败: %v", err)
	}

	if !client.IsConnected() {
		t.Fatal("重连后应该保持连接状态")
	}

	t.Log("重连测试通过")
}

// TestMysqlClientConfiguration 测试配置功能
func TestMysqlClientConfiguration(t *testing.T) {
	// 测试默认配置
	defaultConfig := NewMysqlInfo()
	if defaultConfig.Address != "127.0.0.1:3306" {
		t.Errorf("期望默认地址为127.0.0.1:3306，实际为%s", defaultConfig.Address)
	}

	// 测试自定义配置
	customConfig := &MysqlInfo{
		Address:         "localhost:3306",
		Root:            "admin",
		Password:        "password123",
		Database:        "custom_db",
		MaxOpenConns:    200,
		MaxIdleConns:    20,
		ConnMaxLifetime: 10 * time.Minute,
		ConnMaxIdleTime: 2 * time.Minute,
		MaxRetries:      5,
		RetryInterval:   2 * time.Second,
		ConnectTimeout:  15 * time.Second,
	}

	client := NewMysqlClient(customConfig)
	if client.info.Address != "localhost:3306" {
		t.Errorf("期望地址为localhost:3306，实际为%s", client.info.Address)
	}

	t.Log("配置测试通过")
}

// TestMysqlClientErrorHandling 测试错误处理
func TestMysqlClientErrorHandling(t *testing.T) {
	// 测试无效配置
	invalidConfig := &MysqlInfo{
		Address:  "", // 空地址
		Root:     "root",
		Database: "test",
	}

	client := NewMysqlClient(invalidConfig)
	if err := client.Connect(); err == nil {
		t.Fatal("应该返回配置错误")
	}

	// 测试未连接状态下的操作
	client = NewMysqlClient(testConfig)

	if _, err := client.GetDB(); err == nil {
		t.Fatal("未连接状态下应该返回错误")
	}

	if _, err := client.GetSQLDB(); err == nil {
		t.Fatal("未连接状态下应该返回错误")
	}

	if err := client.HealthCheck(); err == nil {
		t.Fatal("未连接状态下应该返回错误")
	}

	t.Log("错误处理测试通过")
}

// ExampleNewMysqlClient 演示如何创建MysqlClient实例
func ExampleNewMysqlClient() {
	// 使用默认配置创建客户端
	client := NewMysqlClient(nil)
	defer client.Close()

	// 使用自定义配置创建客户端
	customConfig := &MysqlInfo{
		Address:         "localhost:3306",
		Root:            "admin",
		Password:        "password123",
		Database:        "myapp",
		MaxOpenConns:    100,
		MaxIdleConns:    10,
		ConnMaxLifetime: 5 * time.Minute,
		ConnMaxIdleTime: 1 * time.Minute,
		MaxRetries:      3,
		RetryInterval:   5 * time.Second,
		ConnectTimeout:  10 * time.Second,
	}

	client2 := NewMysqlClient(customConfig)
	defer client2.Close()

	fmt.Println("MysqlClient实例创建成功")
	// Output: MysqlClient实例创建成功
}

// ExampleMysqlClient_Connect 演示如何连接数据库
func ExampleMysqlClient_Connect() {
	client := NewMysqlClient(testConfig)
	defer client.Close()

	// 连接到数据库
	if err := client.Connect(); err != nil {
		log.Fatalf("连接失败: %v", err)
	}

	// 检查连接状态
	if client.IsConnected() {
		fmt.Println("数据库连接成功")
	} else {
		fmt.Println("数据库连接失败")
	}

	// Output: 数据库连接成功
}

// ExampleMysqlClient_GetDB 演示如何获取数据库实例并执行操作
func ExampleMysqlClient_GetDB() {
	client := NewMysqlClient(testConfig)
	defer client.Close()

	// 连接数据库
	if err := client.Connect(); err != nil {
		log.Fatalf("连接失败: %v", err)
	}

	// 获取数据库实例
	db, err := client.GetDB()
	if err != nil {
		log.Fatalf("获取数据库实例失败: %v", err)
	}

	// 执行查询
	var count int64
	if err := db.Model(&dbtable.DBUser{}).Count(&count).Error; err != nil {
		log.Fatalf("查询失败: %v", err)
	}

	fmt.Printf("用户总数: %d\n", count)
}

// ExampleMysqlClient_ExecSQL 演示如何执行原生SQL
func ExampleMysqlClient_ExecSQL() {
	client := NewMysqlClient(testConfig)
	defer client.Close()

	// 连接数据库
	if err := client.Connect(); err != nil {
		log.Fatalf("连接失败: %v", err)
	}

	// 执行原生SQL
	sql := "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = ?"
	if err := client.ExecSQL(sql, testConfig.Database); err != nil {
		log.Fatalf("执行SQL失败: %v", err)
	}

	fmt.Println("SQL执行成功")
	// Output: SQL执行成功
}

// ExampleMysqlClient_Stats 演示如何获取连接池统计信息
func ExampleMysqlClient_Stats() {
	client := NewMysqlClient(testConfig)
	defer client.Close()

	// 连接数据库
	if err := client.Connect(); err != nil {
		log.Fatalf("连接失败: %v", err)
	}

	// 获取连接池统计
	stats, err := client.Stats()
	if err != nil {
		log.Fatalf("获取统计信息失败: %v", err)
	}

	fmt.Printf("当前打开连接数: %d\n", stats.OpenConnections)
	fmt.Printf("当前使用中连接数: %d\n", stats.InUse)
	fmt.Printf("当前空闲连接数: %d\n", stats.Idle)
}

// 性能测试
func BenchmarkMysqlClient_Connect(b *testing.B) {
	client := NewMysqlClient(testConfig)
	defer client.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := client.Connect(); err != nil {
			b.Fatalf("连接失败: %v", err)
		}
		client.Disconnect()
	}
}

func BenchmarkMysqlClient_GetDB(b *testing.B) {
	client := NewMysqlClient(testConfig)
	defer client.Close()

	if err := client.Connect(); err != nil {
		b.Fatalf("连接失败: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := client.GetDB(); err != nil {
			b.Fatalf("获取数据库实例失败: %v", err)
		}
	}
}

// 集成测试辅助函数
func setupTestDatabase() (*MysqlClientImpl, error) {
	client := NewMysqlClient(testConfig)
	if err := client.Connect(); err != nil {
		return nil, fmt.Errorf("设置测试数据库失败: %w", err)
	}
	return client, nil
}

func cleanupTestDatabase(client *MysqlClientImpl) {
	if client != nil {
		client.Close()
	}
}

// 测试主函数（用于手动运行）
func TestMain(m *testing.M) {
	// 设置测试环境
	log.Println("开始MySQL客户端测试...")

	// 运行测试
	exitCode := m.Run()

	// 清理测试环境
	log.Println("MySQL客户端测试完成")

	os.Exit(exitCode)
}
