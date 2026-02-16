package game_config

import (
	pitaya "ricebean/pkg"
	"ricebean/pkg/framework/ymd_config"
	"ricebean/pkg/interfaces"
	"ricebean/pkg/modules"
)

/*
	游戏服务器配置管理器-接口

规则：ricebean-config-toos
1:将yaml文件映射成 结构对象 ；
2:将excel 的excel文件里的内容生成对应的yaml文件；
*/
type ConfigManager interface {
	interfaces.Module
	//AddUser(ctx context.Context)
}

func NewConfigManager(app pitaya.Pitaya) ConfigManager {

	return &ConfigManagerImpl{app: app}
}

/*
	游戏服务器配置管理器

规则：
1:；
2:；
*/
type ConfigManagerImpl struct {
	modules.ModuleBase
	app        pitaya.Pitaya
	configInfo *ymd_config.YmdConfigInfo
	configBase ymd_config.YmdConfigBase
}

func (t *ConfigManagerImpl) Init() error {
	t.configInfo = &ymd_config.YmdConfigInfo{}
	t.configBase = ymd_config.NewYmdConfigBase(t.configInfo)

	return nil
}
