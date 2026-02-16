package login_include

import (
	"ricebean/pkg/interfaces"
	"ricebean/z_tools/ProtoToCS/Protocal/pb"
)

type LoginAuthManager interface {
	interfaces.Module

	//----------------------------------------------------------------

	Login(req *pb.Net_Auth_LoginReq) *pb.Net_Auth_LoginRet
	Logout(req *pb.Net_Auth_LogoutReq) *pb.Net_Auth_LogoutRet
	Register(req *pb.Net_Auth_RegisterReq) *pb.Net_Auth_RegisterRet
}
