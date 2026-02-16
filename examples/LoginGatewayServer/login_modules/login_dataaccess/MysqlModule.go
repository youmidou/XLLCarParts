package login_dataaccess

import (
	"errors"
	"fmt"
	"ricebean/examples/LoginGatewayServer/login_modules/login_dataaccess/dbtable"
	"ricebean/pkg/framework/ymd_dataaccess"
	"time"

	"github.com/google/uuid"
)

func NewMysqlModule(dataAccess ymd_dataaccess.YmdDataAccessBase) *MysqlModule {
	t := &MysqlModule{dataAccess: dataAccess}
	return t
}

type MysqlModule struct {
	dataAccess ymd_dataaccess.YmdDataAccessBase
}

func (t *MysqlModule) GetDBUserByUserId(userId string) (*dbtable.DBUser, error) {
	dbSession, err := t.dataAccess.GetMysqlClient().GetDBSession()
	if err != nil {
		return nil, errors.New(fmt.Sprintf("MysqlModule->GetDBUserByUserId(userId:%s)-> fail err:%v\n", userId, err))
	}

	var user dbtable.DBUser
	result := dbSession.Where("user_id = ?", userId).First(&user)

	if result.Error != nil {
		dbSession.Rollback()
		return nil, result.Error
	} else if result.RowsAffected == 0 {
		dbSession.Commit()
		return nil, nil // 没有找到用户，返回 nil
	} else {
		dbSession.Commit()
		return &user, nil
	}
}
func (t *MysqlModule) GetDBUserByDeviceId(deviceId string) (*dbtable.DBUser, error) {
	dbSession, err := t.dataAccess.GetMysqlClient().GetDBSession()
	if err != nil {
		return nil, errors.New(fmt.Sprintf("GetUserByDeviceId(deviceId:%s)-> fail err:%v\n", deviceId, err))
	}

	var user dbtable.DBUser
	result := dbSession.Where("device_id = ?", deviceId).First(&user)

	if result.Error != nil {
		dbSession.Rollback()
		return nil, result.Error
	} else if result.RowsAffected == 0 {
		dbSession.Commit()
		return nil, nil // 没有找到用户，返回 nil
	} else {
		dbSession.Commit()
		return &user, nil
	}
}

func (t *MysqlModule) GetDBUserByFacebookId(facebookId string) (*dbtable.DBUser, error) {
	db, err := t.dataAccess.GetMysqlClient().GetDBSession()
	if err != nil {
		return nil, errors.New(fmt.Sprintf("GetDBUserByFacebookId(facebookId:%s)-> fail err:%v\n", facebookId, err))
	}
	dbUser := &dbtable.DBUser{}
	db.Model(&dbtable.DBUser{}).Where("facebook_id = ?", facebookId).Find(&dbUser)

	return dbUser, nil
}

func (t *MysqlModule) GetDBUserByAppleSubId(appleSubId string) (*dbtable.DBUser, error) {
	db, err := t.dataAccess.GetMysqlClient().GetDBSession()
	if err != nil {
		return nil, errors.New(fmt.Sprintf("MysqlModule->GetDBUserByAppleSubId(appleSubId:%s)-> fail err:%v\n", appleSubId, err))
	}
	dbUser := &dbtable.DBUser{}
	db.Model(&dbtable.DBUser{}).Where("apple_sub_id = ?", appleSubId).Find(&dbUser)

	return dbUser, nil
}

func (t *MysqlModule) CreateDBUser(deviceId string) (*dbtable.DBUser, error) {
	userId := uuid.New().String()
	db, err := t.dataAccess.GetMysqlClient().GetDBSession()
	if err != nil {
		return nil, errors.New(fmt.Sprintf("CreateUser->userId:%s fail:%v\n", userId, err))
	}
	dbUser := &dbtable.DBUser{}
	dbUser.UserId = userId
	dbUser.DeviceId = deviceId
	dbUser.FirstLogin = time.Now() //首次创建
	dbUser.LastLogin = time.Now()  //上次登录时间
	dbUser.LastLogout = time.Now() //上次登出时间

	db.Create(dbUser)
	return dbUser, nil
}

func (t *MysqlModule) SaveDataUser(userId string, dbUser *dbtable.DBUser) error {
	dbSession, err := t.dataAccess.GetMysqlClient().GetDBSession()
	if err != nil {
		return errors.New(fmt.Sprintf("SaveUser->userId:%s fail:%v\n", userId, err))
	}
	dbSession.Save(dbUser)
	return nil
}
