package login_svc

import (
	pitaya "ricebean/pkg"
	"ricebean/pkg/component"
	"ricebean/pkg/timer"
)

func NewLoginHandle(app pitaya.Pitaya) *LoginHandle {
	return &LoginHandle{app: app}
}

type LoginHandle struct {
	component.Base
	app pitaya.Pitaya

	timer *timer.Timer
}

func (t *LoginHandle) Init() {

}
func (t *LoginHandle) AfterInit() {
	/*
		if t.timer != nil {
		}
		t.timer.Stop()
		t.timer = pitaya.NewTimer(time.Second*3, func() {
			count2 := t.app.GetNumberOfConnectedClients()
			println("发送房间链接=>", count2)
			ctx := context.Background()
			enterRoom, ok := t.InternalComm.GetRoom().EnterRoom(ctx)
			if ok != nil {

			}
			if enterRoom != nil {

			}
		})
	*/
}

// 内部接收消息
func (t *LoginHandle) InternalReceivingMessage() {
	//InternalMessageProcessing
}
