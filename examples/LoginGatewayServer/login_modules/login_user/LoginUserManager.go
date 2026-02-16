package login_user

import (
	"errors"
	"ricebean/examples/LoginGatewayServer/login_modules/login_dataaccess"
	"ricebean/examples/_def"
	pitaya "ricebean/pkg"
	"ricebean/pkg/interfaces"
	"ricebean/pkg/logger"
	"ricebean/pkg/modules"
	"ricebean/pkg/timer"
	"time"
)

/*
	全局用户管理器

规则:
1:是被所有其它模块引用的;
*/
type LoginUserManager interface {
	interfaces.Module

	AddLoginUser(user *LoginUser) //添加用户
	GetLoginUser(userId string) *LoginUser
	KickLoginUser(userId string) error // 踢人下线
	KickAllLoginUser()

	//-------------------------
	GetLoginUserNum() int32 //获取用户数量
}

func NewLoginUserManager(app pitaya.Pitaya) LoginUserManager {
	return &LoginUserManagerImpl{
		app:              app,
		mUserList:        make(map[string]*LoginUser), //_def.UserID
		mNetUserMap:      make(map[string]*LoginUser), //_def.GSNetID
		mNickNameUserMap: make(map[string]*LoginUser), //_def.GameName
	}
}

type LoginUserManagerImpl struct {
	modules.ModuleBase
	app               pitaya.Pitaya
	mUserList         map[string]*LoginUser
	mNetUserMap       map[string]*LoginUser
	mNickNameUserMap  map[string]*LoginUser //GameName
	timer             *timer.Timer
	dataAccessManager login_dataaccess.DataAccessManager

	//m_global_server _interfaces.LobbySvc
}

func (t *LoginUserManagerImpl) Init() error {
	t.dataAccessManager = t.app.GetModule(_def.LoginDataAccessManager).(login_dataaccess.DataAccessManager)
	return nil
}

func (t *LoginUserManagerImpl) AfterInit() {

	//15分钟存数Mysql据库
	t.timer = pitaya.NewTimer(time.Second*60*15, func() {
		logger.Log.Info("save all game user data to mysql ...")
		t.SaveAllLoginUser()
	})

}

// 保存所有用户到数据库
func (t *LoginUserManagerImpl) SaveAllLoginUser() error {
	l := len(t.mUserList)
	if l == 0 {
		return nil
	}
	for _, v := range t.mUserList {
		err := t.dataAccessManager.SaveDataUser(v.GetDataUser(), true)
		if err != nil {
			//return errors.New("save user fail")
		}
	}
	return nil
}

func (t *LoginUserManagerImpl) AddLoginUser(user *LoginUser) {
	userId := user.GetUserId()
	nickName := user.GetUserName()

	t.mUserList[userId] = user
	t.mNetUserMap[userId] = user
	t.mNickNameUserMap[nickName] = user
}

// 踢出用户
func (t *LoginUserManagerImpl) KickLoginUser(userId string) error {
	user := t.GetLoginUser(userId)
	if user == nil {
		return nil
	}
	//----保存用户---------------
	err := t.dataAccessManager.SaveDataUser(user.GetDataUser(), true)
	if err != nil {
		return errors.New("LoginUserManagerImpl->KickLoginUser->save login user fail")
	}
	//----删除用户----------------------
	delete(t.mUserList, userId)
	delete(t.mNetUserMap, userId)
	delete(t.mNickNameUserMap, userId)

	return nil
}

// 提出所有游戏用户
func (t *LoginUserManagerImpl) KickAllLoginUser() {
	for userId, _ := range t.mUserList {
		t.KickLoginUser(userId)
	}
}
func (t *LoginUserManagerImpl) GetLoginUser(userId string) *LoginUser {
	return t.mUserList[userId]
}

// 在线人数
func (t *LoginUserManagerImpl) GetLoginUserNum() int32 {
	return int32(len(t.mUserList))
}
