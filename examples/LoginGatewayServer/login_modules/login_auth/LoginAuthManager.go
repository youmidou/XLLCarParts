package login_auth

import (
	"ricebean/examples/LoginGatewayServer/login_include"
	"ricebean/examples/LoginGatewayServer/login_modules/login_dataaccess"
	"ricebean/examples/LoginGatewayServer/login_modules/login_dataaccess/dbtable"
	"ricebean/examples/LoginGatewayServer/login_modules/login_game"
	login_user "ricebean/examples/LoginGatewayServer/login_modules/login_user"
	"ricebean/examples/_def"
	pitaya "ricebean/pkg"
	"ricebean/pkg/framework/ymd_authtoken"
	"ricebean/pkg/modules"
	"ricebean/z_tools/ProtoToCS/Protocal/pb"
)

// CredentialInfo 凭证信息结构 LoginCredential

/*
	登录授权管理器

author:yh 2025.08.21
规则：
1:；
2:；
3:；
*/
func NewLoginAuthManager(app pitaya.Pitaya) login_include.LoginAuthManager {
	t := &LoginAuthManagerImpl{app: app}
	return t
}

type LoginAuthManagerImpl struct {
	modules.ModuleBase
	app                      pitaya.Pitaya
	dataAccessManager        login_dataaccess.DataAccessManager
	loginUserManager         login_user.LoginUserManager
	gameLoadBalancingManager login_game.GameLoadBalancingManager
	at                       *ymd_authtoken.AuthTokenCodec
}

func (t *LoginAuthManagerImpl) Init() error {
	t.dataAccessManager = t.app.GetModule(_def.LoginDataAccessManager).(login_dataaccess.DataAccessManager)
	t.loginUserManager = t.app.GetModule(_def.LoginUserManager).(login_user.LoginUserManager)
	t.gameLoadBalancingManager = t.app.GetModule(_def.LoginGameLoadBalancingManager).(login_game.GameLoadBalancingManager)
	t.at = ymd_authtoken.NewAuthTokenCodec([]byte("your_secret_key"))
	return nil
}

// 登录
func (t *LoginAuthManagerImpl) Login(req *pb.Net_Auth_LoginReq) *pb.Net_Auth_LoginRet {
	ret := &pb.Net_Auth_LoginRet{}
	if len(req.DeviceId) == 0 {
		ret.Ret = 1 //device id is empty
		return ret
	}

	var dbUser *dbtable.DBUser = nil
	var err error
	//----------------rides--mysql--提取数据------------------------------------------------------
	if req.FacebookId != "" {
		dbUser, _ = t.dataAccessManager.GetDBUserByFacebookId(req.FacebookId)
	}
	if dbUser == nil && req.AppleId != "" {
		dbUser, _ = t.dataAccessManager.GetDBUserByAppleSubId(req.AppleId)
	}
	if dbUser == nil && req.DeviceId != "" {
		//----设备Id登录---------------------
		dbUser, _ = t.dataAccessManager.GetDBUserByDeviceId(req.DeviceId)
	}
	//----------------------------------------------------------------

	//创建用户
	if dbUser == nil {
		//userId := uuid.New().String()
		dbUser, err = t.dataAccessManager.CreateUser(req.DeviceId)
		if err != nil {
			ret.Ret = 2 //create user fail
			ret.ErrorMessage = "未知错误"
			return ret
		}
	}

	user := login_user.NewLoginUser(dbUser)
	//----初始化user------
	user.InitializeUser()

	//-------------------------------
	//----负载均衡分配游戏服务器网关地址----------
	gameInfo, err1 := t.gameLoadBalancingManager.GetLoadBalancingGameInfo(user.GetUserId())
	if err1 != nil {
		ret.Ret = 3 //gameLoadBalancing fail
		ret.ErrorMessage = "关服维护中..."
		return ret
	}
	user.SetGameId(gameInfo.GameId)
	ret.GameServerAddress = gameInfo.GameAddress

	//----登录授权token---------------------------
	parsed, _ := t.at.GenerateToken(user.GetUserId(), user.GetGameId())
	/*
		authToken, err := t.at.ParseToken(parsed)
		if err != nil {
		}
		if !t.at.IsExpiresAt(authToken) {
			fmt.Println("Token 过期了", parsed)
		}
	*/
	user.SetAuthToken(parsed)

	t.loginUserManager.AddLoginUser(user)

	//----保存DataLoginUser
	t.dataAccessManager.SaveDataUser(user.GetDataUser(), true)

	ret.Ret = 0
	ret.AuthToken = user.GetAuthToken() //返回登录授权Token
	//ret.LoginUserInfo = user.GetUserInfo()

	return ret
}

// 登出
func (t *LoginAuthManagerImpl) Logout(req *pb.Net_Auth_LogoutReq) *pb.Net_Auth_LogoutRet {

	return &pb.Net_Auth_LogoutRet{}
}

// 注册
func (t *LoginAuthManagerImpl) Register(req *pb.Net_Auth_RegisterReq) *pb.Net_Auth_RegisterRet {

	return &pb.Net_Auth_RegisterRet{}
}

/*
// userId登录
func (t *LoginAuthManagerImpl) LoginByUserId(userId string) (*login_user.LoginUser, error) {
	dbUser, err := t.dataAccessManager.GetDBUserByUserId(userId)
	if err != nil {
		return nil, err
	}
	user := login_user.NewUser(dbUser)
	return user, nil
}

// DeviceId登录
func (t *LoginAuthManagerImpl) LoginByDeviceId(deviceId string) (*login_user.LoginUser, error) {
	dbUser, err := t.dataAccessManager.GetDBUserByUserId(deviceId)
	if err != nil {
		return nil, err
	}
	user := login_user.NewUser(dbUser)
	return user, nil
}

// facebook登录
func (t *LoginAuthManagerImpl) LoginByFacebookId(facebookId string) *login_user.LoginUser {

	return &login_user.LoginUser{}
}

// 苹果账号登录
func (t *LoginAuthManagerImpl) LoginByAppleId(appleId string) *login_user.LoginUser {

	return &login_user.LoginUser{}
}
*/
