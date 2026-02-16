package log_login_collector

import (
	pitaya "ricebean/pkg"
	"ricebean/pkg/component"
	"ricebean/pkg/interfaces"
)

/*
	日志-登录服务器数据收集器

规则:
1:;
2:;
*/
type LogLoginCollectorManager interface {
	interfaces.Module
}

func NewLogLoginCollectorManager(app pitaya.Pitaya) LogLoginCollectorManager {
	t := &LogLoginCollectorManagerImpl{app: app}
	return t
}

type LogLoginCollectorManagerImpl struct {
	component.Base
	app pitaya.Pitaya
}

func (t *LogLoginCollectorManagerImpl) Init() error {
	return nil
}

func (t *LogLoginCollectorManagerImpl) Shutdown() error {
	return nil
}
