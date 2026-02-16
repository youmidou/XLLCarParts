package login_user

import (
	"ricebean/examples/LoginGatewayServer/login_modules/login_dataaccess/dbtable"
	"time"
)

func NewLoginUser(dbUser *dbtable.DBUser) *LoginUser {
	t := &LoginUser{dbUser: dbUser}
	return t
}

/*
	登录用户

规则:
1:LoginUser->DataLoginUser->DBLoginUser
2:;
3:;
*/
type LoginUser struct {
	dbUser    *dbtable.DBUser
	authToken string
}

func (t *LoginUser) InitializeUser() {
	t.dbUser.LastLogin = time.Now()
	t.dbUser.LastLogout = time.Now()

}

func (t *LoginUser) GetDataUser() *dbtable.DBUser {
	return t.dbUser
}

/*
	func (t *LoginUser) GetUserInfo() *pb.Base_Auth_LoginUserInfo {
		d := &pb.Base_Auth_LoginUserInfo{}
		d.UserId = t.dbUser.UserId
		d.UserName = t.dbUser.UserName
		d.Platform = t.dbUser.Platform
		d.AuthToken = t.authToken
		return d
	}
*/
func (t *LoginUser) SetGameId(gameId string) {
	t.dbUser.GameId = gameId
}
func (t *LoginUser) SetAuthToken(authToken string) {
	t.authToken = authToken
}
func (t *LoginUser) GetGameId() string {
	return t.dbUser.GameId
}

func (t *LoginUser) GetUserId() string {
	return t.dbUser.UserId
}

func (t *LoginUser) GetUserName() string {
	return t.dbUser.UserName
}

func (t *LoginUser) GetDeviceId() string {
	return t.dbUser.DeviceId
}

func (t *LoginUser) GetAppleId() string {
	return t.dbUser.AppleSubId
}

func (t *LoginUser) GetPlatform() string {
	return t.dbUser.Platform
}

func (t *LoginUser) GetAuthToken() string {
	return t.authToken
}
