package game_dataaccess

import (
	"errors"
	"fmt"
	"ricebean/examples/GameServer/game_modules/game_dataaccess/dbtable"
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
	//----------------------------------------------------------------
	GetDataGameUser(userId string) (*dbtable.DataGameUser, error)
	CreateDataGameUser(userId string) (*dbtable.DataGameUser, error)
	DeleteGameUser(userId string) error
	SaveDataGameUser(dbGameUser *dbtable.DataGameUser, isMysql bool) //保存
}

func NewDataAccessManager(app pitaya.Pitaya) DataAccessManager {
	t := &DataAccessManagerImpl{app: app}
	return t
}

/*
	数据访问管理器

说明:

	DataAccessManager 同时管理 Redis + MySQL + Mongo

规则：
1:每次读取数据先读取rides没有在读取mysql;
2:每次存储数据先存rides 如果有强制存储则设置isMysql=true;
3:定时每15分钟存储一次mysql数据库；
4:当触发关闭时触发 储存所有修改没有存储的数进行保存
*/
type DataAccessManagerImpl struct {
	component.Base
	app            pitaya.Pitaya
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
			Database:        "ymd_game",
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
	//注册表自动迁移 创建表结构
	t.dataAccess.AutoMigrate(&dbtable.DBRole{}, &dbtable.DBInbox{})
	// 3. 初始化
	err := t.dataAccess.Init()
	if err != nil {
		return errors.New(fmt.Sprintf("initializing DataAccessManager fail: %v\n", err))
	}

	t.redisModule = NewRedisModule(t.dataAccess)
	t.mysqlModule = NewMysqlModule(t.dataAccess)

	return nil
}

// 关闭时候调度
func (t *DataAccessManagerImpl) Shutdown() error {
	//TODO implement me
	if t.dataAccess != nil {
		t.dataAccess.Close()
	}
	return nil
}
func (t *DataAccessManagerImpl) GetDataGameUser(userId string) (*dbtable.DataGameUser, error) {
	//TODO implement me
	if userId == "" {
		return nil, errors.New("DataAccessManagerImpl:GetDataGameUser-->userId is empty")
	}
	dbGameUser, err := t.redisModule.GetDataGameUser(userId)
	if err != nil {
		return nil, errors.New(fmt.Sprintf("GetDataGameUser->t.redisModule.GetDataGameUser(%s)-> fail: %v\n", userId, err))
	}
	if dbGameUser != nil {
		return dbGameUser, nil
	}
	//--------mysql数据库-----------------------------------
	dbGameUser, err = t.mysqlModule.GetDataGameUser(userId)
	if err != nil {
		return nil, errors.New(fmt.Sprintf("GetDataGameUser->t.mysqlModule.GetDataGameUser(%s)-> fail: %v\n", userId, err))
	}
	return dbGameUser, nil
}

// 保存用户
func (t *DataAccessManagerImpl) SaveDataGameUser(dbGameUser *dbtable.DataGameUser, isMysql bool) {
	//TODO implement me

	err := t.redisModule.SaveDataGameUser(dbGameUser)
	if err != nil {
		logger.Log.Error(err.Error())
		return
	}
	if isMysql == false {
		return
	}
	//-----------------------------------------------
	err = t.mysqlModule.SaveDataGameUser(dbGameUser)
	if err != nil {
		logger.Log.Error(err.Error())
	}
}

// userId创建游戏用户数据
func (t *DataAccessManagerImpl) CreateDataGameUser(userId string) (*dbtable.DataGameUser, error) {
	//TODO implement me
	dbGameUser := &dbtable.DataGameUser{}
	dbGameUser.UserId = userId
	//dbGameUser.DBRole
	/*
		DBPlayer, _ := t.redisModule.GetDBPlayer(userId)
		if DBPlayer != nil {
			return DBPlayer, nil
		}
	*/
	/*
		dbGameUser := dbtable.NewDataGameUser(userId)

		//----rides------------------------------------------------
		key := fmt.Sprintf("gameuser:%s", userId)

		gameUserStr, err := t.dataAccess.GetRedisClient().Get(key)
		if err != nil {
			return nil, err
		}
		err = sys_json.UnmarshalFromString(gameUserStr, dbGameUser)
		if err != nil {
			return nil, err
		}
		//----------------------------------------------------------

		db, err := t.dataAccess.GetMysqlClient().GetDB()
		if err != nil {
			return nil, errors.New(fmt.Sprintf("CreateUser->userId:%s fail:%v\n", userId, err))
		}
		dbuser := &dbtable2.DBUser{}
		dbuser.UserId = userId
		//dbuser.DeviceId = deviceId
		dbuser.FirstLogin = time.Now()
		dbuser.LastLogin = time.Now()
		dbuser.LastLogout = time.Now()

		db.Create(dbuser)
	*/
	return nil, nil
}

func (t *DataAccessManagerImpl) DeleteGameUser(userId string) error {
	//TODO implement me
	return nil
}

//-----------------------------------------------------------------
/*
// 创建用户
func (t *DataAccessManagerImpl) CreateUser(ctx context.Context) {
	t.app.RPCTo(ctx, "dbserver", "Lobby.CreateUser", nil, nil)
}

// 删除用户
func (t *DataAccessManagerImpl) DeleteUser() {

}

// 初始化用户
func (t *DataAccessManagerImpl) InitUser() {

}

// 保存用户
func (t *DataAccessManagerImpl) SaveUser() {

}
*/
