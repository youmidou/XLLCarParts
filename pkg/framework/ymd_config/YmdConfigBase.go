package ymd_config

import (
	"ricebean/pkg/interfaces"
	"ricebean/pkg/logger"
	"ricebean/pkg/modules"
)

type YmdConfigInfo struct {
}

func NewYmdConfigBase(configInfo *YmdConfigInfo) YmdConfigBase {
	t := &YmdConfigBaseImpl{
		configInfo: configInfo,
	}
	return t
}

type YmdConfigBase interface {
	interfaces.Module
	Close()
}

/*
	yaml文件的->config配置文件

用的:
1:用yaml文件作为游戏服务器的配置文件;
2:;
规则：
1:；
*/
type YmdConfigBaseImpl struct {
	modules.ModuleBase
	configInfo *YmdConfigInfo
}

func (t *YmdConfigBaseImpl) Init() error {
	logger.Log.Debugf("initializing ConfigBaseImpl...")

	return nil
}

func (t *YmdConfigBaseImpl) Close() {

}
