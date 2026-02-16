package game_dataaccess

import (
	"ricebean/examples/LoginGatewayServer/login_modules/login_dataaccess/dbtable"
)

func NewMongoModule() *MongoModule {
	t := &MongoModule{}
	return t
}

type MongoModule struct {
}

func (t *MongoModule) GetDBUserById(id string) *dbtable.DBUser {

	return nil
}
