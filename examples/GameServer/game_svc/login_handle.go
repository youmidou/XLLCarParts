package game_svc

import (
	"context"
	"ricebean/examples/GameServer/game_include"
	"ricebean/examples/GameServer/game_models"
	"ricebean/examples/GameServer/game_modules/game_dataaccess"

	"ricebean/examples/_def"
	pitaya "ricebean/pkg"
	"ricebean/pkg/component"
	"ricebean/pkg/framework/ymd_authtoken"
	"ricebean/pkg/logger"
	"ricebean/pkg/timer"
	"ricebean/z_tools/ProtoToCS/Protocal/pb"
	"time"
)

/*
	游戏入口处理服务器 ConnectorHandle

author:yh 2025.07.12
规则：
1:
2:
3:
4:
*/
type LoginHandle struct {
	component.Base
	app   pitaya.Pitaya
	timer *timer.Timer
	at    *ymd_authtoken.AuthTokenCodec

	UserManager       game_models.GameUserManager
	LoginManager      game_include.LoginManager
	dataAccessManager game_dataaccess.DataAccessManager
}

func NewLoginHandle(app pitaya.Pitaya) *LoginHandle {
	t := &LoginHandle{app: app}
	return t
}
func (t *LoginHandle) Init() {
	t.at = ymd_authtoken.NewAuthTokenCodec([]byte("your_secret_key"))

	t.LoginManager = t.app.GetModule(_def.LoginManager).(game_include.LoginManager)
	t.UserManager = t.app.GetModule(_def.GameUserManager).(game_models.GameUserManager)
	t.dataAccessManager = t.app.GetModule(_def.DataAccessManager).(game_dataaccess.DataAccessManager)

}
func (t *LoginHandle) AfterInit() {
	/*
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

// -------------------------------------------
// 游戏链接(游戏登录)
func (t *LoginHandle) Login(ctx context.Context, req *pb.Net_Login_LoginReq) *pb.Net_Login_LoginRet {
	ret := &pb.Net_Login_LoginRet{}
	//ret.Ret = 1 //凭据错误
	//return ret
	authToken, err := t.at.ParseToken(req.AuthToken)
	if err != nil {
		ret.Ret = 1 //凭据错误
		return ret
	}
	if t.at.IsExpiresAt(authToken) {
		ret.Ret = 2 //无效凭据
		return ret
	}
	userId := authToken.UserID
	gId := t.app.GetServerID()
	if gId != authToken.GameId {
		ret.Ret = 3 //非法凭据
		return ret
	}

	//#region ======TODO login逻辑===================================================
	//---userId登录-----LoginToken
	//userId := uuid.New().String()
	s := t.app.GetSessionFromCtx(ctx)

	var user *game_models.GameUser = nil
	//检查是否有多设备登录就关掉
	user = t.UserManager.GetGameUserById(userId)
	if user != nil {
		/*
			//---检查是否有多设备登录--------------------
			olds := session.GetSessionByUID(userId)
			if olds != nil && olds.ID() != s.ID() {
				//检查是否有多设备登录就关掉
				logger.Log.Infof("---重复设备登录--- userId:%s", userId)
				olds.Close()
			}*/
	} else {
		dbUser := t.LoginManager.LoadGameUser(userId) //加载用户没有创建游戏用户
		user = t.UserManager.AddGameUser(dbUser)
		if user == nil {
			ret.Ret = 4 //未知错误
			return ret  //errors.New("load gameUser fail")
		}

	}
	user.SetBindContext(ctx)
	_ = s.BindUserId(ctx, userId) //---todo绑定用户Id----
	logger.Log.Info("---s.BindUid userId: s%", userId)

	//#endregion ====================================================================
	user.UpdateStatus()
	//保存用户数据
	t.UserManager.SaveGameUser(user, true)
	//-------------------------------------------------
	ret.ServerTime = time.Now().Unix() //服务器时间
	//ret.Credential = "ssss"            //断线重新链接凭证
	ret.GameUserInfo = user.GetUserInfo()
	return ret
}

// 心跳
func (t *LoginHandle) KeepAlive(ctx context.Context, req *pb.Net_Login_KeepAliveReq) *pb.Net_Login_KeepAliveRet {

	return &pb.Net_Login_KeepAliveRet{}
}

// 断线重连
func (t *LoginHandle) Disconnection(ctx context.Context, req *pb.Net_Login_ReconnectReq) *pb.Net_Login_ReconnectRet {

	return &pb.Net_Login_ReconnectRet{}
}

//--------------------------------------------------

func (t *LoginHandle) Logout(ctx context.Context, req *pb.Net_Login_LogoutReq) (*pb.Net_Login_LogoutRet, error) {

	return &pb.Net_Login_LogoutRet{}, nil
}

/*
func (t *LoginHandle) setDataByCredential(userId string, deviceId string, facebookId string, appleSubId string) (string, error) {
	c := &CredentialInfo{}
	c.UserId = userId
	c.DeviceId = deviceId
	c.FacebookId = facebookId
	c.AppleSubId = appleSubId
	credential, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	return string(credential), nil
}
*/
/*

// 用户登出
func (t *LoginHandle) Logout(ctx context.Context, req *pb.Net_Login_LogoutReq) (*pb.Net_Login_LogoutRet, error) {
	logger := pitaya.GetDefaultLoggerFromCtx(ctx)
	ret := &pb.Net_Login_LogoutRet{}
	logger.Info("开始绑定UserId....")
	s := t.app.GetSessionFromCtx(ctx)
	s.Bind(ctx, "User11111")
	uid := s.UID()
	if uid != "" {

	}
	/*
		deviceId := req.DeviceId //设备Id
		//rides
		//t.setDataByCredential()
		//#region ======TODO login逻辑===================================================
		var user *game_user.GameUser = nil
		//---userId登录-----
		credentialInfo, err := t.getDataByCredential(req.Credential)
		if credentialInfo != nil && err == nil {
			if credentialInfo.UserId != "" && credentialInfo.DeviceId != "" &&
				req.DeviceId == credentialInfo.DeviceId {
				user, err = t.LoginManager.LoginByUserId(credentialInfo.UserId)
				if err != nil {
					logger.Error("<UNK>")
				}
			} else {
				return nil, errors.New("非法用户验证失败")
			}
		}
		//设备Id登录
		if user == nil {
			user, err = t.LoginManager.LoginByDeviceId(deviceId)
			if err != nil {
				return nil, errors.New("create user fail")
			}
		}
		//创建用户
		if user == nil {
			userId := uuid.New().String()
			user, err = t.LoginManager.CreateNewUser(userId)
			if err != nil {
				return nil, errors.New("create user fail")
			}
		}

		//加载dbUser 下的其它引用表
		err = t.LoginManager.LoadingUserData(user)
		if err != nil {
			return nil, errors.New("load user fail")
		}
		//----初始化user------
		user.InitializeUser()
		//#endregion ====================================================================

		// 绑定到Session和缓存到User管理器里
		t.LoginManager.SetSessionBindUser(ctx, user)
		// 保存User
		//t.LoginManager.SaveUserAll()
		//更新用户的credential
		//credential, _ := t.setDataByCredential(user.GetUserId(), user.GetDeviceId(), user.GetFacebookId(), user.GetAppleSubId())
		//ret.Credential = credential

		err = t.UserManager.AddGameUser(user)
		if err != nil {
			return nil, errors.New("add user fail")
		}
		//logger.Infof("Login UserManager->AddLoginUser:UserId: %s, DeviceId: %s", user.GetUserId(), user.GetDeviceId())
*/
//t.LoginManager.LoginResult()
// 添加用户到Session里
//s.SetUser()
/*
		enterRoom, ok := t.roomManager.EnterRoom(ctx) //t.InternalComm.GetRoom().EnterRoom(ctx)
		if ok != nil {
		}
		if enterRoom != nil {
		}
		//t.InternalComm.EnterRoom()
		s.PushToFront(ctx)
		t.UserManager.GetUser("sss")
			err := s.Bind(ctx, "9ss")
			if err != nil {
				logger.Error(fmt.Sprintf("Failed to bind session %s", err))
				return nil, pitaya.Error(err, "RH-000", map[string]string{"failed": "bind"})
			}

			s.Bind(ctx, "999")

	//ctx context.Context, platName _def.PlatName, userId _def.UserID, role_name _def.GameName, netId _def.GSNetID

	//t.UserManager.AddUser(ctx, "platName", "userId")
	//t.UserManager.GetUser(s.UID())
	ret.Ret = 0
	ret.IsFirstLogin = true
	ret.Credential = "sssss"


return ret, nil
}

*/
