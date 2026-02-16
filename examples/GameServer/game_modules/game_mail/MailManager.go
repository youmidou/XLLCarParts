package game_mail

import (
	pitaya "ricebean/pkg"
	"ricebean/pkg/modules"
)

/*
邮件系统
*/
func NewMailManager(app pitaya.Pitaya) *MailManager {
	return &MailManager{app: app}
}

type MailManager struct {
	modules.ModuleBase
	app pitaya.Pitaya
}
