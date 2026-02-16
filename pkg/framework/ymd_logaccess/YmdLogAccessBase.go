package ymd_logaccess

import (
	"ricebean/pkg/interfaces"
	"ricebean/pkg/logger"
	"ricebean/pkg/modules"
)

// ClickHouse 日志访问配置信息
type LogAccessInfo struct {
	Address  string `json:"address"`
	Database string `json:"database"`
	Root     string `json:"root"`
	Password string `json:"password"`
}

/*
日志收集器
*/
func NewLogAccessInfo() *LogAccessInfo {
	return &LogAccessInfo{
		Address:  "127.0.0.1:3306", //localhost:9000
		Root:     "root",           //default
		Password: "12345678",
		Database: "ricebean_log", //日志收集器
	}
}

type YmdLogAccessBase interface {
	interfaces.Module
}

// NewYmdLogAccessBase 创建数据访问基础实例
func NewYmdLogAccessBase(logAccessInfo *LogAccessInfo) YmdLogAccessBase {
	t := &YmdLogAccessBaseImpl{
		logAccessInfo: logAccessInfo,
		//cache:         make(map[string]*CacheItem),
		//cacheMutex:    &sync.RWMutex{},
		//stopChan:      make(chan struct{}),
	}
	return t
}

/*
日志数据搜集器
*/
type YmdLogAccessBaseImpl struct {
	modules.Base
	logAccessInfo *LogAccessInfo
}

// Init 初始化数据访问基础
func (t *YmdLogAccessBaseImpl) Init() error {
	logger.Log.Debugf("initializing LogAccessBase...")

	return nil
}
