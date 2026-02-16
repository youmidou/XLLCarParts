package theme_engine

import (
	pitaya "ricebean/pkg"
	"ricebean/pkg/modules"
)

/*
	主题房间管理器

author:yh 2025.10.01
规则:
1:;
2:;
3:;
4:;
*/
func NewThemeRoomManager(app pitaya.Pitaya) *ThemeRoomManager {
	return &ThemeRoomManager{app: app}
}

type ThemeRoomManager struct {
	modules.ModuleBase
	app pitaya.Pitaya
}

func (t *ThemeRoomManager) Init() error {
	//ThemeConfig
	return nil
}
func (t *ThemeRoomManager) AfterInit() {

}

// 获取主题列表
func (t *ThemeRoomManager) GetThemeList() interface{} {

	return nil
}

// 用户进入主题
func (t *ThemeRoomManager) EnterTheme() error {

	return nil
}

// 用户离开主题
func (t *ThemeRoomManager) LeaveTheme() error {

	return nil
}
