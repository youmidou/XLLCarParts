package login_dataaccess

import (
	"errors"
	"fmt"
	"ricebean/examples/LoginGatewayServer/login_modules/login_dataaccess/dbtable"
	pitaya "ricebean/pkg"
	"ricebean/pkg/component"
	"ricebean/pkg/framework/ymd_dataaccess"
	"ricebean/pkg/framework/ymd_dataaccess/ymd_mysql"
	"ricebean/pkg/framework/ymd_dataaccess/ymd_redis"
	"ricebean/pkg/interfaces"
	"ricebean/pkg/logger"
	"time"
)

type DataAccessManager interface {
	interfaces.Module
	GetDBUserByUserId(userId string) (*dbtable.DBUser, error)
	GetDBUserByDeviceId(deviceId string) (*dbtable.DBUser, error)
	GetDBUserByFacebookId(facebookId string) (*dbtable.DBUser, error)
	GetDBUserByAppleSubId(appleSubId string) (*dbtable.DBUser, error)
	//----------------------------------------------------------------
	//----获取负载均衡游戏服务器Id
	GetGameIdByUserId(userId string) string
	SetGameIdByUserId(userId string, gameId string) error
	//创建用户
	CreateUser(deviceId string) (*dbtable.DBUser, error)
	DeleteUser()
	InitUser()
	SaveDataUser(user *dbtable.DBUser, isMysql bool) error
}

func NewDataAccessManager(app pitaya.Pitaya) DataAccessManager {
	t := &DataAccessManagerImpl{app: app}
	return t
}

/*
	登录-数据访问管理器

author:yh 2025.07.22
规则
1:访问DataAccessServer服务
2:;
*/
type DataAccessManagerImpl struct {
	component.Base
	app pitaya.Pitaya

	dataAccessInfo *ymd_dataaccess.DataAccessInfo
	dataAccess     ymd_dataaccess.YmdDataAccessBase
	redisModule    *RedisModule
	mysqlModule    *MysqlModule
}

func (t *DataAccessManagerImpl) Init() error {
	//TODO implement me
	// 1. 创建配置信息
	t.dataAccessInfo = &ymd_dataaccess.DataAccessInfo{
		MysqlInfo: &ymd_mysql.MysqlInfo{
			Address:         "127.0.0.1:3306",
			Root:            "root",
			Password:        "12345678",
			Database:        "ymd_account",
			MaxOpenConns:    100,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 1 * time.Minute,
			MaxRetries:      3,
			RetryInterval:   5 * time.Second,
			ConnectTimeout:  10 * time.Second,
		},
		RedisInfo: &ymd_redis.RedisInfo{
			Addr:         "127.0.0.1:6378", //"127.0.0.1:6379",
			Password:     "",
			DB:           0,
			MaxRetries:   3,
			PoolSize:     10,
			MinIdleConns: 5,
		},
		/*
			MongoInfo: &ymd_mongo.MongoDBInfo{
				Address:  "127.0.0.1:27017",
				Root:     "admin",
				Password: "password",
				Database: "game_logs",
			},
		*/
	}
	t.dataAccess = ymd_dataaccess.NewYmdDataAccessBase(t.dataAccessInfo)
	//注册表自动迁移
	t.dataAccess.AutoMigrate(&dbtable.DBUser{})
	// 3. 初始化
	err := t.dataAccess.Init()
	if err != nil {
		return errors.New(fmt.Sprintf("initializing DataAccessManager fail: %v\n", err))
	}

	t.redisModule = NewRedisModule(t.dataAccess)
	t.mysqlModule = NewMysqlModule(t.dataAccess)

	return nil
}

func (t *DataAccessManagerImpl) Shutdown() error {
	//TODO implement me

	return nil
}

func (t *DataAccessManagerImpl) GetGameIdByUserId(userId string) string {
	var gameId string
	//----rides 获取数据-----
	gameId, _ = t.redisModule.GetGameIdByUserId(userId)
	return gameId
}
func (t *DataAccessManagerImpl) SetGameIdByUserId(userId string, gameId string) error {
	//----rides 获取数据-----
	err := t.redisModule.SetGameIdByUserId(userId, gameId)
	return err
}

// --------------------------------------------------------------------

func (t *DataAccessManagerImpl) GetDBUserByUserId(userId string) (*dbtable.DBUser, error) {
	var dbUser *dbtable.DBUser
	var err error
	//----rides 获取数据-----
	dbUser, err = t.redisModule.GetDBUserByUserId(userId)
	if dbUser != nil {
		return dbUser, nil
	}
	//----mysql 获取数据-----
	dbUser, err = t.mysqlModule.GetDBUserByUserId(userId)
	return dbUser, err
}

// 设备id获取用户信息
func (t *DataAccessManagerImpl) GetDBUserByDeviceId(deviceId string) (*dbtable.DBUser, error) {
	//TODO implement me
	var dbUser *dbtable.DBUser
	var err error
	//----rides 获取数据-----
	dbUser, err = t.redisModule.GetDBUserByDeviceId(deviceId)
	if dbUser != nil {
		return dbUser, nil
	}
	//----mysql 获取数据-----
	dbUser, err = t.mysqlModule.GetDBUserByDeviceId(deviceId)
	if err != nil {
		return nil, err
	}
	//缓存key
	t.redisModule.CacheBindUserIdByDeviceId(deviceId, dbUser.UserId)
	return dbUser, nil
}

func (t *DataAccessManagerImpl) GetDBUserByFacebookId(facebookId string) (*dbtable.DBUser, error) {
	var dbUser *dbtable.DBUser
	var err error
	//----rides 获取数据-----
	dbUser, err = t.redisModule.GetDBUserByFacebookId(facebookId)
	if dbUser != nil {
		return dbUser, nil
	}
	//----mysql 获取数据-----
	dbUser, err = t.mysqlModule.GetDBUserByFacebookId(facebookId)
	if err != nil {
		return nil, err
	}
	//缓存key
	t.redisModule.CacheBindUserIdByFacebookId(facebookId, dbUser.UserId)
	return dbUser, nil

}

func (t *DataAccessManagerImpl) GetDBUserByAppleSubId(appleSubId string) (*dbtable.DBUser, error) {
	var dbUser *dbtable.DBUser
	var err error
	//----rides 获取数据-----
	dbUser, err = t.redisModule.GetDBUserByAppleSubId(appleSubId)
	if dbUser != nil {
		return dbUser, nil
	}
	//----mysql 获取数据-----
	dbUser, err = t.mysqlModule.GetDBUserByAppleSubId(appleSubId)
	if err != nil {
		return nil, err
	}
	//缓存key
	err2 := t.redisModule.CacheBindUserIdByAppleSubId(appleSubId, dbUser.UserId)
	if err2 != nil {
		//t.app.
	}
	return dbUser, nil

}

// 创建User
func (t *DataAccessManagerImpl) CreateUser(deviceId string) (*dbtable.DBUser, error) {
	var dbUser *dbtable.DBUser
	var err error
	//----mysql 获取数据-----
	dbUser, err = t.mysqlModule.CreateDBUser(deviceId)
	if err != nil {
		return nil, err
	}
	if dbUser == nil {
		return nil, errors.New(fmt.Sprintf("CreateUser fail, device id is nil"))
	}
	//----缓冲rides数据-----
	t.redisModule.SetDBUserByUserId(dbUser.UserId, dbUser)
	return dbUser, nil
}

// 保存用户
func (t *DataAccessManagerImpl) SaveDataUser(dbUser *dbtable.DBUser, isMysql bool) error {
	if dbUser == nil {
		return errors.New(fmt.Sprintf("SaveDataUser fail, dbUser is nil"))
	}
	var err error
	dbUser.LastLogout = time.Now() //最后一次登出时间

	//----rides 获取数据-----
	err = t.redisModule.SetDBUserByUserId(dbUser.UserId, dbUser)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("redisModule->SaveDataUser(userId:%s) fail err:%s", dbUser.UserId, err.Error()))
	}
	if !isMysql {
		return nil
	}
	//----mysql 获取数据-----
	err = t.mysqlModule.SaveDataUser(dbUser.UserId, dbUser)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("mysqlModule->SaveDataUser(userId:%s) fail err:%s", dbUser.UserId, err.Error()))
	}
	return nil
}

func (t *DataAccessManagerImpl) InitUser() {
	//TODO implement me

}
func (t *DataAccessManagerImpl) DeleteUser() {
	//TODO implement me

}
