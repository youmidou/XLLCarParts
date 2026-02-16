package login_dataaccess

import (
	"encoding/json"
	"fmt"
	"ricebean/examples/LoginGatewayServer/login_modules/login_dataaccess/dbtable"
	"ricebean/pkg/framework/ymd_dataaccess"
	"time"
)

func NewRedisModule(dataAccess ymd_dataaccess.YmdDataAccessBase) *RedisModule {
	t := &RedisModule{dataAccess: dataAccess}
	return t
}

type RedisModule struct {
	dataAccess ymd_dataaccess.YmdDataAccessBase
}

func (t *RedisModule) GetDBUserByUserId(userId string) (*dbtable.DBUser, error) {
	key := fmt.Sprintf("userId:%s", userId)
	str, err := t.dataAccess.GetRedisClient().Get(key)
	if err != nil {
		return nil, err
	}
	dbUser := &dbtable.DBUser{}
	err = json.Unmarshal([]byte(str), dbUser)
	if err != nil {
		return nil, err
	}
	return dbUser, nil
}

// 设置dbUser
func (t *RedisModule) SetDBUserByUserId(userId string, dbUser *dbtable.DBUser) error {
	key := fmt.Sprintf("userId:%s", userId)
	str, err := json.Marshal(dbUser)
	if err != nil {
		return err
	}
	//有效期5天
	err = t.dataAccess.GetRedisClient().Set(key, str, 5*24*time.Hour)
	return err
}
func (t *RedisModule) GetDBUserByDeviceId(deviceId string) (*dbtable.DBUser, error) {
	key := fmt.Sprintf("deviceId:%s", deviceId)
	userId, err := t.dataAccess.GetRedisClient().Get(key)
	if err != nil {
		return nil, err
	}
	return t.GetDBUserByUserId(userId)
}
func (t *RedisModule) GetDBUserByFacebookId(facebookId string) (*dbtable.DBUser, error) {
	key := fmt.Sprintf("facebookId:%s", facebookId)
	userId, err := t.dataAccess.GetRedisClient().Get(key)
	if err != nil {
		return nil, err
	}
	return t.GetDBUserByUserId(userId)
}
func (t *RedisModule) GetDBUserByAppleSubId(appleSubId string) (*dbtable.DBUser, error) {
	key := fmt.Sprintf("appleSubId:%s", appleSubId)
	userId, err := t.dataAccess.GetRedisClient().Get(key)
	if err != nil {
		return nil, err
	}
	return t.GetDBUserByUserId(userId)
}

func (t *RedisModule) CacheBindUserIdByDeviceId(deviceId string, userId string) error {
	key := fmt.Sprintf("deviceId:%s", deviceId)
	str, err := json.Marshal(userId)
	if err != nil {
		return err
	}
	//有效期5天
	err = t.dataAccess.GetRedisClient().Set(key, str, 5*24*time.Hour)
	return err
}
func (t *RedisModule) CacheBindUserIdByFacebookId(facebookId string, userId string) error {
	key := fmt.Sprintf("facebookId:%s", facebookId)
	str, err := json.Marshal(userId)
	if err != nil {
		return err
	}
	//有效期5天
	err = t.dataAccess.GetRedisClient().Set(key, str, 5*24*time.Hour)
	return err
}
func (t *RedisModule) CacheBindUserIdByAppleSubId(facebookId string, userId string) error {
	key := fmt.Sprintf("applesubId:%s", facebookId)
	str, err := json.Marshal(userId)
	if err != nil {
		return err
	}
	//有效期5天
	err = t.dataAccess.GetRedisClient().Set(key, str, 5*24*time.Hour)
	return err
}

// 获取负载均衡的userId 对应的gameId
func (t *RedisModule) GetGameIdByUserId(userId string) (string, error) {
	key := fmt.Sprintf("gameId:%s", userId)
	gameId, err := t.dataAccess.GetRedisClient().Get(key)
	if err != nil {
		return "", err
	}
	return gameId, nil
}

func (t *RedisModule) SetGameIdByUserId(userId string, gameId string) error {
	key := fmt.Sprintf("gameId:%s", userId)
	//有效期5天
	err := t.dataAccess.GetRedisClient().Set(key, gameId, 5*24*time.Hour)
	return err
}

/*
func (t *RedisModule) GetDBUserByUserId(userId int64) (*dbtable2.DBUser, error) {
	key := fmt.Sprintf("user:%d", userId)
	dbuser := &dbtable2.DBUser{}
	userstr, err := t.dataAccess.GetRedisClient().Get(key)
	if err != nil {
		return nil, err
	}
	err = sys_json.UnmarshalFromString(userstr, dbuser)
	if err != nil {
	}
	return dbuser, nil
}

// 保存DBUser到Rides数据库
func (t *RedisModule) SetDBUserByUserId(userId string, dbUser *dbtable2.DBUser) error {
	key := fmt.Sprintf("user:%d", userId)
	//有效期5天
	err := t.dataAccess.GetRedisClient().Set(key, dbUser, 5*24*time.Hour)
	if err != nil {
		return err
	}
	return nil
}
*/
