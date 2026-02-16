package game_svc

import (
	pitaya "ricebean/pkg"
	"ricebean/pkg/component"
)

type ThemeHandle struct {
	component.Base
	app pitaya.Pitaya
}

func NewThemeHandle(app pitaya.Pitaya) *ThemeHandle {
	t := &ThemeHandle{app: app}
	return t

}

/*
func (t *ThemeHandle) EnterTheme(ctx context.Context, req *pb.Net_Game_Theme_EnterThemeReq) (*pb.Net_Login_Auth_LoginRet, error) {

		return nil
	}
*/
func (t *ThemeHandle) LeaveTheme() {

}
