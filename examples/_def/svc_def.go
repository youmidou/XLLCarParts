package _def

// ---进程服务器定义----
const (
	LoginGatewayServer = "LoginGateway" //代理服务器
	GameServer         = "Game"         //游戏服务器
	AdminServer        = "Admin"        //后台管理服务器
	LogCollectorServer = "Log"          //日志搜集服务器 Collector
)

//#region ======TODO LoginServer====登录服务器=====================================

// ----登录服务器----模块----------------
const (
	LoginDataAccessManager        = "LoginDataAccessManager"
	LoginUserManager              = "LoginUserManager"
	LoginAuthManager              = "LoginAuthManager"              //登录授权管理器
	LoginGameLoadBalancingManager = "LoginGameLoadBalancingManager" //游戏服负载均衡管理器
	LoginWebManager               = "LoginWebManager"               //代理web管理器
)

// ----登录处理服务--------------------
const (
	LoginHandle = "Login_Handle" //内部代理服务器
)

//#endregion ====================================================================

//#region ======TODO GameServer====游戏服务器=====================================

// ----游戏服----模块----------------
const (
	//InternalComm      = "InternalComm" //内部通讯
	ConnectionManager = "ConnectionManager"
	ConfigManager     = "ConfigManager"
	DataAccessManager = "DataAccessManager"
	GameUserManager   = "GameUserManager"

	LoginManager    = "LoginManager" //登录模块
	MailManager     = "MailManager"
	RankManager     = "RankManager"
	ActivityManager = "ActivityManager"
	ShopManager     = "ShopManager"
	RoomManager     = "RoomManager"
	ThemeManager    = "ThemeManager"
	AdminManager    = "AdminManager"

	ZJHManager = "ZJHManager" //子游戏
)

// ----游戏服----服务----------------
const (
	LoginSvc    = "Login"
	ShopSvc     = "Shop"
	ActivitySvc = "Activity"
	RankSvc     = "Rank"
	ZJHSvc      = "ZJH"
	AdminSvc    = "Admin"
)

//#endregion ====================================================================

//#region ======TODO AdminServer====游戏后台服务器=====================================

// ----游戏后台服----模块----------------
const (
	AdminConfigManager     = "AdminConfigManager"
	AdminDataAccessManager = "AdminDataAccessManager"
	AdminLoginManager      = "AdminLoginManager"
	AdminRechargeManager   = "AdminRechargeManager" //充值模块管理器
	AdminWebManage         = "AdminWebManage"       //web模块管理器
)

// ----游戏后台服----服务----------------
const (
	AdminRemoteSvc = "AdminRemote"
)

//#endregion ====================================================================
