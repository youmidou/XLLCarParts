package message

import (
	"errors"
	"fmt"
	"strings"
	"sync"
)

const (
	msgHeadLength = 4
)

var (
	routesCodesMutex = sync.RWMutex{}
	routes           = make(map[string]int32) // route map to code
	codes            = make(map[int32]string) // code map to route
)

// Errors that could be occurred in message codec
var (
	ErrWrongMessageType  = errors.New("wrong message type")
	ErrInvalidMessage    = errors.New("invalid message")
	ErrRouteInfoNotFound = errors.New("route info not found in dictionary")
)

// Message represents a unmarshaled message or a message which to be marshaled
/*
func Routable(t Type) bool {
	return t == Request || t == Notify || t == Push
}
*/

// SetDictionary set routes map which be used to compress route.
func SetDictionary(dict map[string]int32) error {
	if dict == nil {
		return nil
	}
	routesCodesMutex.Lock()
	defer routesCodesMutex.Unlock()

	for route, code := range dict {
		r := strings.TrimSpace(route)

		// duplication check
		if _, ok := routes[r]; ok {
			return fmt.Errorf("duplicated route(route: %s, code: %d)", r, code)
		}

		if _, ok := codes[code]; ok {
			return fmt.Errorf("duplicated route(route: %s, code: %d)", r, code)
		}

		// update map, using last value when key duplicated
		routes[r] = code
		codes[code] = r
	}

	return nil
}

// 消息Id--转换-->路由地址
func GetRouteByMsgId(msgId int32) string {

	return codes[msgId]
}

// GetDictionary gets the routes map which is used to compress route.
func GetDictionary() map[string]int32 {
	routesCodesMutex.RLock()
	defer routesCodesMutex.RUnlock()
	dict := make(map[string]int32)
	for k, v := range routes {
		dict[k] = v
	}
	return dict
}
