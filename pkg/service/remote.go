package service

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"ricebean/pkg/errors2"
	"ricebean/pkg/logger"
	"time"

	"github.com/golang/protobuf/proto"

	"ricebean/pkg/agent"
	"ricebean/pkg/cluster"
	"ricebean/pkg/component"
	"ricebean/pkg/constants"
	pcontext "ricebean/pkg/context"
	"ricebean/pkg/pipeline"
	"ricebean/pkg/protos"
	"ricebean/pkg/route"
	"ricebean/pkg/router"
	"ricebean/pkg/serialize"
	"ricebean/pkg/session"
	"ricebean/pkg/tracing"
	"ricebean/pkg/util"
)

// RemoteService struct
type RemoteService struct {
	protos.UnimplementedPitayaServer // 嵌入以支持新版本的 gRPC 接口
	baseService
	rpcServer              cluster.RPCServer
	serviceDiscovery       cluster.ServiceDiscovery
	serializer             serialize.Serializer
	rpcClient              cluster.RPCClient
	services               map[string]*component.Service // all registered service
	router                 *router.Router
	server                 *cluster.Server // server obj
	remoteBindingListeners []cluster.RemoteBindingListener
	remoteHooks            *pipeline.RemoteHooks
	sessionPool            session.SessionPool
	handlerPool            *HandlerPool
	remotes                map[string]*component.Remote // all remote method
}

// NewRemoteService creates and return a new RemoteService
func NewRemoteService(
	rpcClient cluster.RPCClient,
	rpcServer cluster.RPCServer,
	sd cluster.ServiceDiscovery,

	serializer serialize.Serializer,

	router *router.Router,
	server *cluster.Server,
	sessionPool session.SessionPool,
	remoteHooks *pipeline.RemoteHooks,
	handlerHooks *pipeline.HandlerHooks,
	handlerPool *HandlerPool,
) *RemoteService {
	remote := &RemoteService{
		services:               make(map[string]*component.Service),
		rpcClient:              rpcClient,
		rpcServer:              rpcServer,
		serviceDiscovery:       sd,
		serializer:             serializer,
		router:                 router,
		server:                 server,
		remoteBindingListeners: make([]cluster.RemoteBindingListener, 0),
		sessionPool:            sessionPool,
		handlerPool:            handlerPool,
		remotes:                make(map[string]*component.Remote),
	}

	remote.remoteHooks = remoteHooks
	remote.handlerHooks = handlerHooks

	return remote
}

func (r *RemoteService) remoteProcess(
	ctx context.Context,
	server *cluster.Server,
	a agent.Agent,
	route *route.Route,
	msg *protos.Base_InternalMessage,
) {
	//.messageCodec. 内部发送->封装消息---NC
	res, err := r.remoteCall(ctx, server, protos.RPCType_Sys, route, a.GetSession(), msg)
	if err != nil {
		logger.Log.Errorf("Failed to process remote server: %s", err.Error())
		a.AnswerWithError(ctx, msg.MsgId, err)
		return
	}
	err = a.GetSession().ResponseMID(ctx, msg.MsgId, res.Msg)
	if err != nil {
		logger.Log.Errorf("Failed to respond to remote server: %s", err.Error())
		a.AnswerWithError(ctx, msg.MsgId, err)
	}
}

// AddRemoteBindingListener adds a listener
func (r *RemoteService) AddRemoteBindingListener(bindingListener cluster.RemoteBindingListener) {
	r.remoteBindingListeners = append(r.remoteBindingListeners, bindingListener)
}

// Call processes a remote call
func (r *RemoteService) CallForwarding(ctx context.Context, req *protos.Net_InternalForwardingMessageReq) (*protos.Net_InternalForwardingMessageRet, error) {
	c, err := util.GetContextFromRequest(req, r.server.ID)
	c = util.StartSpanFromRequest(c, r.server.ID, req.GetMsg().GetRoute())
	defer tracing.FinishSpan(c, err)
	var ret *protos.Net_InternalForwardingMessageRet

	if err == nil {
		result := make(chan *protos.Net_InternalForwardingMessageRet, 1)
		go func() {
			result <- processRemoteMessage(c, req, r)
		}()

		reqTimeout := pcontext.GetFromPropagateCtx(ctx, constants.RequestTimeout)
		if reqTimeout != nil {
			var timeout time.Duration
			timeout, err = time.ParseDuration(reqTimeout.(string))
			if err == nil {
				select {
				case <-time.After(timeout):
					err = constants.ErrRPCRequestTimeout
				case res := <-result:
					return res, nil
				}
			}
		} else {
			res := <-result
			return res, nil
		}
	}

	if err != nil {
		ret = &protos.Net_InternalForwardingMessageRet{
			Error: &protos.Base_Error{
				Code: errors2.ErrInternalCode,
				Msg:  err.Error(),
			},
		}
	}

	if ret.Error != nil {
		err = errors.New(ret.Error.Msg)
	}

	return ret, err
}

// SessionBindRemote is called when a remote server binds a user session and want us to acknowledge it
func (r *RemoteService) SessionBindRemote(ctx context.Context, msg *protos.Net_BindUserIdReq) (*protos.Net_BindUserIdRet, error) {
	for _, r := range r.remoteBindingListeners {
		r.OnUserBind(msg.Uid, msg.Fid)
	}
	return &protos.Net_BindUserIdRet{}, nil
}

// PushToUser sends a push to user
func (r *RemoteService) PushToUser(ctx context.Context, push *protos.Net_InternalPushMessageReq) (*protos.Net_InternalPushMessageRet, error) {
	logger.Log.Debugf("sending push to user %s: %v", push.GetUid(), string(push.Data))
	s := r.sessionPool.GetSessionByUID(push.GetUid())
	if s != nil {
		err := s.Push(push.Route, push.Data)
		if err != nil {
			return nil, err
		}
		return &protos.Net_InternalPushMessageRet{}, nil
	}
	return nil, constants.ErrSessionNotFound
}

// KickUser sends a kick to user
func (r *RemoteService) KickUser(ctx context.Context, kick *protos.Net_KickUserReq) (*protos.Net_KickUserRet, error) {
	logger.Log.Debugf("sending kick to user %s", kick.GetUserId())
	s := r.sessionPool.GetSessionByUID(kick.GetUserId())
	if s != nil {
		err := s.Kick(ctx)
		if err != nil {
			return nil, err
		}
		return &protos.Net_KickUserRet{
			Kicked: true,
		}, nil
	}
	return nil, constants.ErrSessionNotFound
}

// DoRPC do rpc and get answer
func (r *RemoteService) DoRPC(ctx context.Context, serverID string, route *route.Route, protoData []byte) (*protos.Net_InternalForwardingMessageRet, error) {
	msg := &protos.Base_InternalMessage{
		//Type:  protos.MsgType_Request,
		Route: route.Short(),
		Data:  protoData,
	}

	if serverID == "" {
		return r.remoteCall(ctx, nil, protos.RPCType_User, route, nil, msg)
	}

	target, _ := r.serviceDiscovery.GetServer(serverID)
	if target == nil {
		return nil, constants.ErrServerNotFound
	}

	return r.remoteCall(ctx, target, protos.RPCType_User, route, nil, msg)
}

// RPC 返回消息和错误
func (r *RemoteService) RPC(ctx context.Context, serverID string, route *route.Route, req proto.Message, ret proto.Message) error {
	var data []byte
	var err error
	if req != nil {
		data, err = proto.Marshal(req)
		if err != nil {
			return err
		}
	}
	res, err := r.DoRPC(ctx, serverID, route, data)
	if err != nil {
		return err
	}
	if res.Error != nil {
		return errors.New(res.Error.String())
	} else {
		err = r.serializer.Unmarshal(res.Msg.Data, ret)
		if err != nil {
			return err
		}
	}

	return nil

}

// Register registers components
func (r *RemoteService) Register(comp component.Component, opts []component.Option) error {
	s := component.NewService(comp, opts)

	if _, ok := r.services[s.Name]; ok {
		return fmt.Errorf("remote: service already defined: %s", s.Name)
	}

	if err := s.ExtractRemote(); err != nil {
		return err
	}

	r.services[s.Name] = s
	// register all remotes
	for name, remote := range s.Remotes {
		r.remotes[fmt.Sprintf("%s.%s", s.Name, name)] = remote
	}

	return nil
}

func processRemoteMessage(ctx context.Context, req *protos.Net_InternalForwardingMessageReq, r *RemoteService) *protos.Net_InternalForwardingMessageRet {
	rt, err := route.Decode(req.GetMsg().GetRoute())
	if err != nil {
		response := &protos.Net_InternalForwardingMessageRet{
			Error: &protos.Base_Error{
				Code: errors2.ErrBadRequestCode,
				Msg:  "cannot decode route",
				Metadata: map[string]string{
					"route": req.GetMsg().GetRoute(),
				},
			},
		}
		return response
	}

	switch {
	case req.Type == protos.RPCType_Sys:
		return r.handleRPCSys(ctx, req, rt)
	case req.Type == protos.RPCType_User:
		return r.handleRPCUser(ctx, req, rt)
	default:
		return &protos.Net_InternalForwardingMessageRet{
			Error: &protos.Base_Error{
				Code: errors2.ErrBadRequestCode,
				Msg:  "invalid rpc type",
				Metadata: map[string]string{
					"route": req.GetMsg().GetRoute(),
				},
			},
		}
	}
}

func (r *RemoteService) handleRPCUser(ctx context.Context, req *protos.Net_InternalForwardingMessageReq, rt *route.Route) *protos.Net_InternalForwardingMessageRet {
	remote, ok := r.remotes[rt.Short()]
	if !ok {
		logger.Log.Warnf("pitaya/remote: %s not found", rt.Short())
		response := &protos.Net_InternalForwardingMessageRet{
			Error: &protos.Base_Error{
				Code: errors2.ErrNotFoundCode,
				Msg:  "route not found",
				Metadata: map[string]string{
					"route": rt.Short(),
				},
			},
		}
		return response
	}

	var ret interface{}
	var arg interface{}
	var err error

	if remote.HasArgs {
		arg, err = unmarshalRemoteArg(remote, req.GetMsg().GetData())
		if err != nil {
			response := &protos.Net_InternalForwardingMessageRet{
				Error: &protos.Base_Error{
					Code: errors2.ErrBadRequestCode,
					Msg:  err.Error(),
				},
			}
			return response
		}
	}

	ctx, arg, err = r.remoteHooks.BeforeHandler.ExecuteBeforePipeline(ctx, arg)
	if err != nil {
		response := &protos.Net_InternalForwardingMessageRet{
			Error: &protos.Base_Error{
				Code: errors2.ErrInternalCode,
				Msg:  err.Error(),
			},
		}
		return response
	}

	params := []reflect.Value{remote.Receiver, reflect.ValueOf(ctx)}
	if remote.HasArgs {
		params = append(params, reflect.ValueOf(arg))
	}
	ret, err = util.Pcall(remote.Method, params)

	ret, err = r.remoteHooks.AfterHandler.ExecuteAfterPipeline(ctx, ret, err)
	if err != nil {
		response := &protos.Net_InternalForwardingMessageRet{
			Error: &protos.Base_Error{
				Code: errors2.ErrUnknownCode,
				Msg:  err.Error(),
			},
		}
		if val, ok := err.(*errors2.Error); ok {
			response.Error.Code = val.Code
			if val.Metadata != nil {
				response.Error.Metadata = val.Metadata
			}
		}
		return response
	}

	var b *protos.Base_InternalMessage

	if ret != nil {
		msg_byte, err2 := r.serializer.Marshal(ret)
		if err2 != nil {
			response := &protos.Net_InternalForwardingMessageRet{
				Error: &protos.Base_Error{
					Code: errors2.ErrUnknownCode,
					Msg:  constants.ErrWrongValueType.Error(),
				},
			}
			return response

		}
		imsg := &protos.Base_InternalMessage{}
		imsg.Route = req.Msg.Route
		imsg.MsgId = req.Msg.MsgId
		imsg.Data = msg_byte
		b = imsg
	}

	response := &protos.Net_InternalForwardingMessageRet{}
	response.Msg = b
	return response
}

func (r *RemoteService) handleRPCSys(ctx context.Context, req *protos.Net_InternalForwardingMessageReq, rt *route.Route) *protos.Net_InternalForwardingMessageRet {
	reply := req.Reply
	response := &protos.Net_InternalForwardingMessageRet{}
	// (warning) a new agent is created for every new request
	a, err := agent.NewRemote(
		req.GetSession(),
		reply,
		r.rpcClient,
		r.serializer,
		r.serviceDiscovery,
		req.FrontendID,
		r.sessionPool,
	)
	if err != nil {
		logger.Log.Warn("pitaya/handler: cannot instantiate remote agent")
		response := &protos.Net_InternalForwardingMessageRet{
			Error: &protos.Base_Error{
				Code: errors2.ErrInternalCode,
				Msg:  err.Error(),
			},
		}
		return response
	}

	ret, err := r.handlerPool.ProcessHandlerMessage(ctx, rt, r.serializer, r.handlerHooks, a.Session, req.Msg.Data, true)
	if err != nil {
		logger.Log.Warnf(err.Error())
		response = &protos.Net_InternalForwardingMessageRet{
			Error: &protos.Base_Error{
				Code: errors2.ErrUnknownCode,
				Msg:  err.Error(),
			},
		}
		if val, ok := err.(*errors2.Error); ok {
			response.Error.Code = val.Code
			if val.Metadata != nil {
				response.Error.Metadata = val.Metadata
			}
		}
	} else {
		msg := &protos.Base_InternalMessage{}
		msg.Route = req.Msg.Route
		msg.MsgId = req.Msg.MsgId
		msg.Data = ret
		response = &protos.Net_InternalForwardingMessageRet{Msg: msg}
	}
	return response
}

func (r *RemoteService) remoteCall(
	ctx context.Context,
	server *cluster.Server,
	rpcType protos.RPCType,
	route *route.Route,
	session session.Session,
	msg *protos.Base_InternalMessage,
) (*protos.Net_InternalForwardingMessageRet, error) {
	svType := route.SvType

	var err error
	target := server

	if target == nil {
		target, err = r.router.Route(ctx, rpcType, svType, route, msg)
		if err != nil {
			logger.Log.Errorf("error making call for route %s: %w", route.String(), err)
			return nil, errors2.NewError(err, errors2.ErrInternalCode)
		}
	}

	res, err := r.rpcClient.Call(ctx, rpcType, route, session, msg, target)
	if err != nil {
		logger.Log.Errorf("error making call to target with id %s, route %s and host %s: %w", target.ID, route.String(), target.Hostname, err)
		return nil, err
	}
	return res, err
}

// DumpServices outputs all registered services
func (r *RemoteService) DumpServices() {
	for name := range r.remotes {
		logger.Log.Infof("registered remote %s", name)
	}
}
