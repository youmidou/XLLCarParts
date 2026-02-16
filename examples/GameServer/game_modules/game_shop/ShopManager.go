package game_shop

import (
	pitaya "ricebean/pkg"
	"ricebean/pkg/modules"
)

func NewShopManager(app pitaya.Pitaya) *ShopManager {
	return &ShopManager{app: app}
}

type ShopManager struct {
	modules.ModuleBase
	app pitaya.Pitaya
}
