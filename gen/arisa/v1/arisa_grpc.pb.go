package arisav1

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
	emptypb "google.golang.org/protobuf/types/known/emptypb"
)

const _ = grpc.SupportPackageIsVersion9

const (
	Arisa_HealthCheck_FullMethodName       = "/arisa.v1.Arisa/HealthCheck"
	Arisa_SubscribeEvents_FullMethodName   = "/arisa.v1.Arisa/SubscribeEvents"
	Arisa_Reply_FullMethodName             = "/arisa.v1.Arisa/Reply"
	Arisa_MarkRead_FullMethodName          = "/arisa.v1.Arisa/MarkRead"
	Arisa_EnterChannel_FullMethodName      = "/arisa.v1.Arisa/EnterChannel"
	Arisa_SendMedia_FullMethodName         = "/arisa.v1.Arisa/SendMedia"
	Arisa_SendMediaByChunk_FullMethodName  = "/arisa.v1.Arisa/SendMediaByChunk"
	Arisa_GetUser_FullMethodName           = "/arisa.v1.Arisa/GetUser"
	Arisa_GetUsers_FullMethodName          = "/arisa.v1.Arisa/GetUsers"
	Arisa_GetChannel_FullMethodName        = "/arisa.v1.Arisa/GetChannel"
	Arisa_GetMessage_FullMethodName        = "/arisa.v1.Arisa/GetMessage"
	Arisa_GetMessages_FullMethodName       = "/arisa.v1.Arisa/GetMessages"
	Arisa_GetChannelMembers_FullMethodName = "/arisa.v1.Arisa/GetChannelMembers"
	Arisa_RawQuery_FullMethodName          = "/arisa.v1.Arisa/RawQuery"
	Arisa_Decrypt_FullMethodName           = "/arisa.v1.Arisa/Decrypt"
	Arisa_GetCredential_FullMethodName     = "/arisa.v1.Arisa/GetCredential"
)

type ArisaClient interface {
	HealthCheck(ctx context.Context, in *emptypb.Empty, opts ...grpc.CallOption) (*emptypb.Empty, error)
	SubscribeEvents(ctx context.Context, in *SubscribeEventsRequest, opts ...grpc.CallOption) (grpc.ServerStreamingClient[Event], error)
	Reply(ctx context.Context, in *ReplyRequest, opts ...grpc.CallOption) (*emptypb.Empty, error)
	MarkRead(ctx context.Context, in *MarkReadRequest, opts ...grpc.CallOption) (*emptypb.Empty, error)
	EnterChannel(ctx context.Context, in *EnterChannelRequest, opts ...grpc.CallOption) (*emptypb.Empty, error)
	SendMedia(ctx context.Context, in *SendMediaRequest, opts ...grpc.CallOption) (*emptypb.Empty, error)
	SendMediaByChunk(ctx context.Context, opts ...grpc.CallOption) (grpc.ClientStreamingClient[SendMediaByChunkRequest, emptypb.Empty], error)
	GetUser(ctx context.Context, in *GetUserRequest, opts ...grpc.CallOption) (*Member, error)
	GetUsers(ctx context.Context, in *GetUsersRequest, opts ...grpc.CallOption) (*GetUsersResponse, error)
	GetChannel(ctx context.Context, in *GetChannelRequest, opts ...grpc.CallOption) (*Channel, error)
	GetMessage(ctx context.Context, in *GetMessageRequest, opts ...grpc.CallOption) (*Event, error)
	GetMessages(ctx context.Context, in *GetMessagesRequest, opts ...grpc.CallOption) (*GetMessagesResponse, error)
	GetChannelMembers(ctx context.Context, in *GetChannelMembersRequest, opts ...grpc.CallOption) (*ChannelMembers, error)
	RawQuery(ctx context.Context, in *RawQueryRequest, opts ...grpc.CallOption) (*RawQueryResponse, error)
	Decrypt(ctx context.Context, in *DecryptRequest, opts ...grpc.CallOption) (*DecryptResponse, error)
	GetCredential(ctx context.Context, in *emptypb.Empty, opts ...grpc.CallOption) (*Credential, error)
}

type arisaClient struct {
	cc grpc.ClientConnInterface
}

func NewArisaClient(cc grpc.ClientConnInterface) ArisaClient {
	return &arisaClient{cc}
}

func (c *arisaClient) HealthCheck(ctx context.Context, in *emptypb.Empty, opts ...grpc.CallOption) (*emptypb.Empty, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(emptypb.Empty)
	err := c.cc.Invoke(ctx, Arisa_HealthCheck_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *arisaClient) SubscribeEvents(ctx context.Context, in *SubscribeEventsRequest, opts ...grpc.CallOption) (grpc.ServerStreamingClient[Event], error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	stream, err := c.cc.NewStream(ctx, &Arisa_ServiceDesc.Streams[0], Arisa_SubscribeEvents_FullMethodName, cOpts...)
	if err != nil {
		return nil, err
	}
	x := &grpc.GenericClientStream[SubscribeEventsRequest, Event]{ClientStream: stream}
	if err := x.ClientStream.SendMsg(in); err != nil {
		return nil, err
	}
	if err := x.ClientStream.CloseSend(); err != nil {
		return nil, err
	}
	return x, nil
}

type Arisa_SubscribeEventsClient = grpc.ServerStreamingClient[Event]

func (c *arisaClient) Reply(ctx context.Context, in *ReplyRequest, opts ...grpc.CallOption) (*emptypb.Empty, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(emptypb.Empty)
	err := c.cc.Invoke(ctx, Arisa_Reply_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *arisaClient) MarkRead(ctx context.Context, in *MarkReadRequest, opts ...grpc.CallOption) (*emptypb.Empty, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(emptypb.Empty)
	err := c.cc.Invoke(ctx, Arisa_MarkRead_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *arisaClient) EnterChannel(ctx context.Context, in *EnterChannelRequest, opts ...grpc.CallOption) (*emptypb.Empty, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(emptypb.Empty)
	err := c.cc.Invoke(ctx, Arisa_EnterChannel_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *arisaClient) SendMedia(ctx context.Context, in *SendMediaRequest, opts ...grpc.CallOption) (*emptypb.Empty, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(emptypb.Empty)
	err := c.cc.Invoke(ctx, Arisa_SendMedia_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *arisaClient) SendMediaByChunk(ctx context.Context, opts ...grpc.CallOption) (grpc.ClientStreamingClient[SendMediaByChunkRequest, emptypb.Empty], error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	stream, err := c.cc.NewStream(ctx, &Arisa_ServiceDesc.Streams[1], Arisa_SendMediaByChunk_FullMethodName, cOpts...)
	if err != nil {
		return nil, err
	}
	x := &grpc.GenericClientStream[SendMediaByChunkRequest, emptypb.Empty]{ClientStream: stream}
	return x, nil
}

type Arisa_SendMediaByChunkClient = grpc.ClientStreamingClient[SendMediaByChunkRequest, emptypb.Empty]

func (c *arisaClient) GetUser(ctx context.Context, in *GetUserRequest, opts ...grpc.CallOption) (*Member, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(Member)
	err := c.cc.Invoke(ctx, Arisa_GetUser_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *arisaClient) GetUsers(ctx context.Context, in *GetUsersRequest, opts ...grpc.CallOption) (*GetUsersResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetUsersResponse)
	err := c.cc.Invoke(ctx, Arisa_GetUsers_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *arisaClient) GetChannel(ctx context.Context, in *GetChannelRequest, opts ...grpc.CallOption) (*Channel, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(Channel)
	err := c.cc.Invoke(ctx, Arisa_GetChannel_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *arisaClient) GetMessage(ctx context.Context, in *GetMessageRequest, opts ...grpc.CallOption) (*Event, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(Event)
	err := c.cc.Invoke(ctx, Arisa_GetMessage_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *arisaClient) GetMessages(ctx context.Context, in *GetMessagesRequest, opts ...grpc.CallOption) (*GetMessagesResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetMessagesResponse)
	err := c.cc.Invoke(ctx, Arisa_GetMessages_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *arisaClient) GetChannelMembers(ctx context.Context, in *GetChannelMembersRequest, opts ...grpc.CallOption) (*ChannelMembers, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(ChannelMembers)
	err := c.cc.Invoke(ctx, Arisa_GetChannelMembers_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *arisaClient) RawQuery(ctx context.Context, in *RawQueryRequest, opts ...grpc.CallOption) (*RawQueryResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(RawQueryResponse)
	err := c.cc.Invoke(ctx, Arisa_RawQuery_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *arisaClient) Decrypt(ctx context.Context, in *DecryptRequest, opts ...grpc.CallOption) (*DecryptResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(DecryptResponse)
	err := c.cc.Invoke(ctx, Arisa_Decrypt_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *arisaClient) GetCredential(ctx context.Context, in *emptypb.Empty, opts ...grpc.CallOption) (*Credential, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(Credential)
	err := c.cc.Invoke(ctx, Arisa_GetCredential_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type ArisaServer interface {
	HealthCheck(context.Context, *emptypb.Empty) (*emptypb.Empty, error)
	SubscribeEvents(*SubscribeEventsRequest, grpc.ServerStreamingServer[Event]) error
	Reply(context.Context, *ReplyRequest) (*emptypb.Empty, error)
	MarkRead(context.Context, *MarkReadRequest) (*emptypb.Empty, error)
	EnterChannel(context.Context, *EnterChannelRequest) (*emptypb.Empty, error)
	SendMedia(context.Context, *SendMediaRequest) (*emptypb.Empty, error)
	SendMediaByChunk(grpc.ClientStreamingServer[SendMediaByChunkRequest, emptypb.Empty]) error
	GetUser(context.Context, *GetUserRequest) (*Member, error)
	GetUsers(context.Context, *GetUsersRequest) (*GetUsersResponse, error)
	GetChannel(context.Context, *GetChannelRequest) (*Channel, error)
	GetMessage(context.Context, *GetMessageRequest) (*Event, error)
	GetMessages(context.Context, *GetMessagesRequest) (*GetMessagesResponse, error)
	GetChannelMembers(context.Context, *GetChannelMembersRequest) (*ChannelMembers, error)
	RawQuery(context.Context, *RawQueryRequest) (*RawQueryResponse, error)
	Decrypt(context.Context, *DecryptRequest) (*DecryptResponse, error)
	GetCredential(context.Context, *emptypb.Empty) (*Credential, error)
	mustEmbedUnimplementedArisaServer()
}

type UnimplementedArisaServer struct{}

func (UnimplementedArisaServer) HealthCheck(context.Context, *emptypb.Empty) (*emptypb.Empty, error) {
	return nil, status.Error(codes.Unimplemented, "method HealthCheck not implemented")
}
func (UnimplementedArisaServer) SubscribeEvents(*SubscribeEventsRequest, grpc.ServerStreamingServer[Event]) error {
	return status.Error(codes.Unimplemented, "method SubscribeEvents not implemented")
}
func (UnimplementedArisaServer) Reply(context.Context, *ReplyRequest) (*emptypb.Empty, error) {
	return nil, status.Error(codes.Unimplemented, "method Reply not implemented")
}
func (UnimplementedArisaServer) MarkRead(context.Context, *MarkReadRequest) (*emptypb.Empty, error) {
	return nil, status.Error(codes.Unimplemented, "method MarkRead not implemented")
}
func (UnimplementedArisaServer) EnterChannel(context.Context, *EnterChannelRequest) (*emptypb.Empty, error) {
	return nil, status.Error(codes.Unimplemented, "method EnterChannel not implemented")
}
func (UnimplementedArisaServer) SendMedia(context.Context, *SendMediaRequest) (*emptypb.Empty, error) {
	return nil, status.Error(codes.Unimplemented, "method SendMedia not implemented")
}
func (UnimplementedArisaServer) SendMediaByChunk(grpc.ClientStreamingServer[SendMediaByChunkRequest, emptypb.Empty]) error {
	return status.Error(codes.Unimplemented, "method SendMediaByChunk not implemented")
}
func (UnimplementedArisaServer) GetUser(context.Context, *GetUserRequest) (*Member, error) {
	return nil, status.Error(codes.Unimplemented, "method GetUser not implemented")
}
func (UnimplementedArisaServer) GetUsers(context.Context, *GetUsersRequest) (*GetUsersResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method GetUsers not implemented")
}
func (UnimplementedArisaServer) GetChannel(context.Context, *GetChannelRequest) (*Channel, error) {
	return nil, status.Error(codes.Unimplemented, "method GetChannel not implemented")
}
func (UnimplementedArisaServer) GetMessage(context.Context, *GetMessageRequest) (*Event, error) {
	return nil, status.Error(codes.Unimplemented, "method GetMessage not implemented")
}
func (UnimplementedArisaServer) GetMessages(context.Context, *GetMessagesRequest) (*GetMessagesResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method GetMessages not implemented")
}
func (UnimplementedArisaServer) GetChannelMembers(context.Context, *GetChannelMembersRequest) (*ChannelMembers, error) {
	return nil, status.Error(codes.Unimplemented, "method GetChannelMembers not implemented")
}
func (UnimplementedArisaServer) RawQuery(context.Context, *RawQueryRequest) (*RawQueryResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method RawQuery not implemented")
}
func (UnimplementedArisaServer) Decrypt(context.Context, *DecryptRequest) (*DecryptResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method Decrypt not implemented")
}
func (UnimplementedArisaServer) GetCredential(context.Context, *emptypb.Empty) (*Credential, error) {
	return nil, status.Error(codes.Unimplemented, "method GetCredential not implemented")
}
func (UnimplementedArisaServer) mustEmbedUnimplementedArisaServer() {}
func (UnimplementedArisaServer) testEmbeddedByValue()               {}

type UnsafeArisaServer interface {
	mustEmbedUnimplementedArisaServer()
}

func RegisterArisaServer(s grpc.ServiceRegistrar, srv ArisaServer) {

	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&Arisa_ServiceDesc, srv)
}

func _Arisa_HealthCheck_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(emptypb.Empty)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ArisaServer).HealthCheck(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: Arisa_HealthCheck_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ArisaServer).HealthCheck(ctx, req.(*emptypb.Empty))
	}
	return interceptor(ctx, in, info, handler)
}

func _Arisa_SubscribeEvents_Handler(srv interface{}, stream grpc.ServerStream) error {
	m := new(SubscribeEventsRequest)
	if err := stream.RecvMsg(m); err != nil {
		return err
	}
	return srv.(ArisaServer).SubscribeEvents(m, &grpc.GenericServerStream[SubscribeEventsRequest, Event]{ServerStream: stream})
}

type Arisa_SubscribeEventsServer = grpc.ServerStreamingServer[Event]

func _Arisa_Reply_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ReplyRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ArisaServer).Reply(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: Arisa_Reply_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ArisaServer).Reply(ctx, req.(*ReplyRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _Arisa_MarkRead_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(MarkReadRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ArisaServer).MarkRead(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: Arisa_MarkRead_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ArisaServer).MarkRead(ctx, req.(*MarkReadRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _Arisa_EnterChannel_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(EnterChannelRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ArisaServer).EnterChannel(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: Arisa_EnterChannel_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ArisaServer).EnterChannel(ctx, req.(*EnterChannelRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _Arisa_SendMedia_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(SendMediaRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ArisaServer).SendMedia(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: Arisa_SendMedia_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ArisaServer).SendMedia(ctx, req.(*SendMediaRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _Arisa_SendMediaByChunk_Handler(srv interface{}, stream grpc.ServerStream) error {
	return srv.(ArisaServer).SendMediaByChunk(&grpc.GenericServerStream[SendMediaByChunkRequest, emptypb.Empty]{ServerStream: stream})
}

type Arisa_SendMediaByChunkServer = grpc.ClientStreamingServer[SendMediaByChunkRequest, emptypb.Empty]

func _Arisa_GetUser_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetUserRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ArisaServer).GetUser(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: Arisa_GetUser_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ArisaServer).GetUser(ctx, req.(*GetUserRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _Arisa_GetUsers_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetUsersRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ArisaServer).GetUsers(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: Arisa_GetUsers_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ArisaServer).GetUsers(ctx, req.(*GetUsersRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _Arisa_GetChannel_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetChannelRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ArisaServer).GetChannel(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: Arisa_GetChannel_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ArisaServer).GetChannel(ctx, req.(*GetChannelRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _Arisa_GetMessage_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetMessageRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ArisaServer).GetMessage(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: Arisa_GetMessage_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ArisaServer).GetMessage(ctx, req.(*GetMessageRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _Arisa_GetMessages_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetMessagesRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ArisaServer).GetMessages(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: Arisa_GetMessages_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ArisaServer).GetMessages(ctx, req.(*GetMessagesRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _Arisa_GetChannelMembers_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetChannelMembersRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ArisaServer).GetChannelMembers(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: Arisa_GetChannelMembers_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ArisaServer).GetChannelMembers(ctx, req.(*GetChannelMembersRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _Arisa_RawQuery_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(RawQueryRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ArisaServer).RawQuery(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: Arisa_RawQuery_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ArisaServer).RawQuery(ctx, req.(*RawQueryRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _Arisa_Decrypt_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(DecryptRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ArisaServer).Decrypt(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: Arisa_Decrypt_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ArisaServer).Decrypt(ctx, req.(*DecryptRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _Arisa_GetCredential_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(emptypb.Empty)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ArisaServer).GetCredential(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: Arisa_GetCredential_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ArisaServer).GetCredential(ctx, req.(*emptypb.Empty))
	}
	return interceptor(ctx, in, info, handler)
}

var Arisa_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "arisa.v1.Arisa",
	HandlerType: (*ArisaServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "HealthCheck",
			Handler:    _Arisa_HealthCheck_Handler,
		},
		{
			MethodName: "Reply",
			Handler:    _Arisa_Reply_Handler,
		},
		{
			MethodName: "MarkRead",
			Handler:    _Arisa_MarkRead_Handler,
		},
		{
			MethodName: "EnterChannel",
			Handler:    _Arisa_EnterChannel_Handler,
		},
		{
			MethodName: "SendMedia",
			Handler:    _Arisa_SendMedia_Handler,
		},
		{
			MethodName: "GetUser",
			Handler:    _Arisa_GetUser_Handler,
		},
		{
			MethodName: "GetUsers",
			Handler:    _Arisa_GetUsers_Handler,
		},
		{
			MethodName: "GetChannel",
			Handler:    _Arisa_GetChannel_Handler,
		},
		{
			MethodName: "GetMessage",
			Handler:    _Arisa_GetMessage_Handler,
		},
		{
			MethodName: "GetMessages",
			Handler:    _Arisa_GetMessages_Handler,
		},
		{
			MethodName: "GetChannelMembers",
			Handler:    _Arisa_GetChannelMembers_Handler,
		},
		{
			MethodName: "RawQuery",
			Handler:    _Arisa_RawQuery_Handler,
		},
		{
			MethodName: "Decrypt",
			Handler:    _Arisa_Decrypt_Handler,
		},
		{
			MethodName: "GetCredential",
			Handler:    _Arisa_GetCredential_Handler,
		},
	},
	Streams: []grpc.StreamDesc{
		{
			StreamName:    "SubscribeEvents",
			Handler:       _Arisa_SubscribeEvents_Handler,
			ServerStreams: true,
		},
		{
			StreamName:    "SendMediaByChunk",
			Handler:       _Arisa_SendMediaByChunk_Handler,
			ClientStreams: true,
		},
	},
	Metadata: "arisa.proto",
}
