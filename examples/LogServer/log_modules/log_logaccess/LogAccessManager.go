package log_logaccess

import (
	pitaya "ricebean/pkg"
	"ricebean/pkg/component"
	"ricebean/pkg/framework/ymd_dataaccess/ymd_clickhouse"
	"ricebean/pkg/interfaces"
)

type LogAccessManager interface {
	interfaces.Module
}

func NewLogAccessManager(app pitaya.Pitaya) LogAccessManager {
	t := &LogAccessManagerImpl{app: app}
	return t
}

/*
	日志访问管理器

说明:

	LogAccessManager 同时管理 Redis + MySQL + Mongo

规则：
1:每次读取数据先读取rides没有在读取mysql;
2:每次存储数据先存rides 如果有强制存储则设置isMysql=true;
3:定时每15分钟存储一次mysql数据库；
4:当触发关闭时触发 储存所有修改没有存储的数进行保存
*/
type LogAccessManagerImpl struct {
	component.Base
	app              pitaya.Pitaya
	clickhouseClient ymd_clickhouse.ClickhouseClient
}

func (t *LogAccessManagerImpl) Init() error {
	//TODO implement me
	// 1. 创建配置信息
	t.clickhouseClient = ymd_clickhouse.NewClickhouseClient(nil)

	return nil
}

// 关闭时候调度
func (t *LogAccessManagerImpl) Shutdown() error {
	//TODO implement me
	if t.clickhouseClient != nil {
		t.clickhouseClient.Close()
	}
	return nil
}
