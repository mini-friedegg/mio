package arisav1

import (
	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	protoimpl "google.golang.org/protobuf/runtime/protoimpl"
	emptypb "google.golang.org/protobuf/types/known/emptypb"
	reflect "reflect"
	sync "sync"
	unsafe "unsafe"
)

const (
	_ = protoimpl.EnforceVersion(20 - protoimpl.MinVersion)

	_ = protoimpl.EnforceVersion(protoimpl.MaxVersion - 20)
)

type MediaMode int32

const (
	MediaMode_MEDIA_MODE_SINGLE   MediaMode = 0
	MediaMode_MEDIA_MODE_MULTIPLE MediaMode = 1
)

var (
	MediaMode_name = map[int32]string{
		0: "MEDIA_MODE_SINGLE",
		1: "MEDIA_MODE_MULTIPLE",
	}
	MediaMode_value = map[string]int32{
		"MEDIA_MODE_SINGLE":   0,
		"MEDIA_MODE_MULTIPLE": 1,
	}
)

func (x MediaMode) Enum() *MediaMode {
	p := new(MediaMode)
	*p = x
	return p
}

func (x MediaMode) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (MediaMode) Descriptor() protoreflect.EnumDescriptor {
	return file_arisa_proto_enumTypes[0].Descriptor()
}

func (MediaMode) Type() protoreflect.EnumType {
	return &file_arisa_proto_enumTypes[0]
}

func (x MediaMode) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

func (MediaMode) EnumDescriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{0}
}

type ProfileType int32

const (
	ProfileType_PROFILE_TYPE_UNKNOWN ProfileType = 0
	ProfileType_PROFILE_TYPE_DEFAULT ProfileType = 1
	ProfileType_PROFILE_TYPE_KAKAO   ProfileType = 2
	ProfileType_PROFILE_TYPE_OPEN    ProfileType = 3
)

var (
	ProfileType_name = map[int32]string{
		0: "PROFILE_TYPE_UNKNOWN",
		1: "PROFILE_TYPE_DEFAULT",
		2: "PROFILE_TYPE_KAKAO",
		3: "PROFILE_TYPE_OPEN",
	}
	ProfileType_value = map[string]int32{
		"PROFILE_TYPE_UNKNOWN": 0,
		"PROFILE_TYPE_DEFAULT": 1,
		"PROFILE_TYPE_KAKAO":   2,
		"PROFILE_TYPE_OPEN":    3,
	}
)

func (x ProfileType) Enum() *ProfileType {
	p := new(ProfileType)
	*p = x
	return p
}

func (x ProfileType) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (ProfileType) Descriptor() protoreflect.EnumDescriptor {
	return file_arisa_proto_enumTypes[1].Descriptor()
}

func (ProfileType) Type() protoreflect.EnumType {
	return &file_arisa_proto_enumTypes[1]
}

func (x ProfileType) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

func (ProfileType) EnumDescriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{1}
}

type LinkMemberType int32

const (
	LinkMemberType_LINK_MEMBER_TYPE_UNKNOWN   LinkMemberType = 0
	LinkMemberType_LINK_MEMBER_TYPE_HOST      LinkMemberType = 1
	LinkMemberType_LINK_MEMBER_TYPE_MEMBER    LinkMemberType = 2
	LinkMemberType_LINK_MEMBER_TYPE_MODERATOR LinkMemberType = 3
	LinkMemberType_LINK_MEMBER_TYPE_BOT       LinkMemberType = 4
)

var (
	LinkMemberType_name = map[int32]string{
		0: "LINK_MEMBER_TYPE_UNKNOWN",
		1: "LINK_MEMBER_TYPE_HOST",
		2: "LINK_MEMBER_TYPE_MEMBER",
		3: "LINK_MEMBER_TYPE_MODERATOR",
		4: "LINK_MEMBER_TYPE_BOT",
	}
	LinkMemberType_value = map[string]int32{
		"LINK_MEMBER_TYPE_UNKNOWN":   0,
		"LINK_MEMBER_TYPE_HOST":      1,
		"LINK_MEMBER_TYPE_MEMBER":    2,
		"LINK_MEMBER_TYPE_MODERATOR": 3,
		"LINK_MEMBER_TYPE_BOT":       4,
	}
)

func (x LinkMemberType) Enum() *LinkMemberType {
	p := new(LinkMemberType)
	*p = x
	return p
}

func (x LinkMemberType) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (LinkMemberType) Descriptor() protoreflect.EnumDescriptor {
	return file_arisa_proto_enumTypes[2].Descriptor()
}

func (LinkMemberType) Type() protoreflect.EnumType {
	return &file_arisa_proto_enumTypes[2]
}

func (x LinkMemberType) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

func (LinkMemberType) EnumDescriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{2}
}

type MessageScope int32

const (
	MessageScope_MESSAGE_SCOPE_UNKNOWN MessageScope = 0
	MessageScope_MESSAGE_SCOPE_CHANNEL MessageScope = 1
	MessageScope_MESSAGE_SCOPE_THREAD  MessageScope = 2
	MessageScope_MESSAGE_SCOPE_ALL     MessageScope = 3
)

var (
	MessageScope_name = map[int32]string{
		0: "MESSAGE_SCOPE_UNKNOWN",
		1: "MESSAGE_SCOPE_CHANNEL",
		2: "MESSAGE_SCOPE_THREAD",
		3: "MESSAGE_SCOPE_ALL",
	}
	MessageScope_value = map[string]int32{
		"MESSAGE_SCOPE_UNKNOWN": 0,
		"MESSAGE_SCOPE_CHANNEL": 1,
		"MESSAGE_SCOPE_THREAD":  2,
		"MESSAGE_SCOPE_ALL":     3,
	}
)

func (x MessageScope) Enum() *MessageScope {
	p := new(MessageScope)
	*p = x
	return p
}

func (x MessageScope) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (MessageScope) Descriptor() protoreflect.EnumDescriptor {
	return file_arisa_proto_enumTypes[3].Descriptor()
}

func (MessageScope) Type() protoreflect.EnumType {
	return &file_arisa_proto_enumTypes[3]
}

func (x MessageScope) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

func (MessageScope) EnumDescriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{3}
}

type SubscribeEventsRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *SubscribeEventsRequest) Reset() {
	*x = SubscribeEventsRequest{}
	mi := &file_arisa_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SubscribeEventsRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SubscribeEventsRequest) ProtoMessage() {}

func (x *SubscribeEventsRequest) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*SubscribeEventsRequest) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{0}
}

type ReplyRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	ChannelId     int64                  `protobuf:"varint,1,opt,name=channel_id,json=channelId,proto3" json:"channel_id,omitempty"`
	Message       string                 `protobuf:"bytes,2,opt,name=message,proto3" json:"message,omitempty"`
	ThreadId      *int64                 `protobuf:"varint,3,opt,name=thread_id,json=threadId,proto3,oneof" json:"thread_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ReplyRequest) Reset() {
	*x = ReplyRequest{}
	mi := &file_arisa_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ReplyRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ReplyRequest) ProtoMessage() {}

func (x *ReplyRequest) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ReplyRequest) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{1}
}

func (x *ReplyRequest) GetChannelId() int64 {
	if x != nil {
		return x.ChannelId
	}
	return 0
}

func (x *ReplyRequest) GetMessage() string {
	if x != nil {
		return x.Message
	}
	return ""
}

func (x *ReplyRequest) GetThreadId() int64 {
	if x != nil && x.ThreadId != nil {
		return *x.ThreadId
	}
	return 0
}

type MarkReadRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	ChannelId     int64                  `protobuf:"varint,1,opt,name=channel_id,json=channelId,proto3" json:"channel_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *MarkReadRequest) Reset() {
	*x = MarkReadRequest{}
	mi := &file_arisa_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *MarkReadRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*MarkReadRequest) ProtoMessage() {}

func (x *MarkReadRequest) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*MarkReadRequest) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{2}
}

func (x *MarkReadRequest) GetChannelId() int64 {
	if x != nil {
		return x.ChannelId
	}
	return 0
}

type EnterChannelRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	ChannelId     int64                  `protobuf:"varint,1,opt,name=channel_id,json=channelId,proto3" json:"channel_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *EnterChannelRequest) Reset() {
	*x = EnterChannelRequest{}
	mi := &file_arisa_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *EnterChannelRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*EnterChannelRequest) ProtoMessage() {}

func (x *EnterChannelRequest) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*EnterChannelRequest) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{3}
}

func (x *EnterChannelRequest) GetChannelId() int64 {
	if x != nil {
		return x.ChannelId
	}
	return 0
}

type MediaFile struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Name          *string                `protobuf:"bytes,1,opt,name=name,proto3,oneof" json:"name,omitempty"`
	Mime          string                 `protobuf:"bytes,2,opt,name=mime,proto3" json:"mime,omitempty"`
	Data          []byte                 `protobuf:"bytes,3,opt,name=data,proto3" json:"data,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *MediaFile) Reset() {
	*x = MediaFile{}
	mi := &file_arisa_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *MediaFile) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*MediaFile) ProtoMessage() {}

func (x *MediaFile) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[4]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*MediaFile) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{4}
}

func (x *MediaFile) GetName() string {
	if x != nil && x.Name != nil {
		return *x.Name
	}
	return ""
}

func (x *MediaFile) GetMime() string {
	if x != nil {
		return x.Mime
	}
	return ""
}

func (x *MediaFile) GetData() []byte {
	if x != nil {
		return x.Data
	}
	return nil
}

type SendMediaRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	ChannelId     int64                  `protobuf:"varint,1,opt,name=channel_id,json=channelId,proto3" json:"channel_id,omitempty"`
	Mode          MediaMode              `protobuf:"varint,2,opt,name=mode,proto3,enum=arisa.v1.MediaMode" json:"mode,omitempty"`
	Files         []*MediaFile           `protobuf:"bytes,3,rep,name=files,proto3" json:"files,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *SendMediaRequest) Reset() {
	*x = SendMediaRequest{}
	mi := &file_arisa_proto_msgTypes[5]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SendMediaRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SendMediaRequest) ProtoMessage() {}

func (x *SendMediaRequest) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[5]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*SendMediaRequest) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{5}
}

func (x *SendMediaRequest) GetChannelId() int64 {
	if x != nil {
		return x.ChannelId
	}
	return 0
}

func (x *SendMediaRequest) GetMode() MediaMode {
	if x != nil {
		return x.Mode
	}
	return MediaMode_MEDIA_MODE_SINGLE
}

func (x *SendMediaRequest) GetFiles() []*MediaFile {
	if x != nil {
		return x.Files
	}
	return nil
}

type SendMediaByChunkRequest struct {
	state protoimpl.MessageState `protogen:"open.v1"`

	Payload       isSendMediaByChunkRequest_Payload `protobuf_oneof:"payload"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *SendMediaByChunkRequest) Reset() {
	*x = SendMediaByChunkRequest{}
	mi := &file_arisa_proto_msgTypes[6]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SendMediaByChunkRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SendMediaByChunkRequest) ProtoMessage() {}

func (x *SendMediaByChunkRequest) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[6]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*SendMediaByChunkRequest) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{6}
}

func (x *SendMediaByChunkRequest) GetPayload() isSendMediaByChunkRequest_Payload {
	if x != nil {
		return x.Payload
	}
	return nil
}

func (x *SendMediaByChunkRequest) GetMetadata() *SendMediaByChunkMetadata {
	if x != nil {
		if x, ok := x.Payload.(*SendMediaByChunkRequest_Metadata); ok {
			return x.Metadata
		}
	}
	return nil
}

func (x *SendMediaByChunkRequest) GetFileMetadata() *MediaFileMetadata {
	if x != nil {
		if x, ok := x.Payload.(*SendMediaByChunkRequest_FileMetadata); ok {
			return x.FileMetadata
		}
	}
	return nil
}

func (x *SendMediaByChunkRequest) GetChunk() []byte {
	if x != nil {
		if x, ok := x.Payload.(*SendMediaByChunkRequest_Chunk); ok {
			return x.Chunk
		}
	}
	return nil
}

type isSendMediaByChunkRequest_Payload interface {
	isSendMediaByChunkRequest_Payload()
}

type SendMediaByChunkRequest_Metadata struct {
	Metadata *SendMediaByChunkMetadata `protobuf:"bytes,1,opt,name=metadata,proto3,oneof"`
}

type SendMediaByChunkRequest_FileMetadata struct {
	FileMetadata *MediaFileMetadata `protobuf:"bytes,2,opt,name=file_metadata,json=fileMetadata,proto3,oneof"`
}

type SendMediaByChunkRequest_Chunk struct {
	Chunk []byte `protobuf:"bytes,3,opt,name=chunk,proto3,oneof"`
}

func (*SendMediaByChunkRequest_Metadata) isSendMediaByChunkRequest_Payload() {}

func (*SendMediaByChunkRequest_FileMetadata) isSendMediaByChunkRequest_Payload() {}

func (*SendMediaByChunkRequest_Chunk) isSendMediaByChunkRequest_Payload() {}

type SendMediaByChunkMetadata struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	ChannelId     int64                  `protobuf:"varint,1,opt,name=channel_id,json=channelId,proto3" json:"channel_id,omitempty"`
	FileCount     uint32                 `protobuf:"varint,2,opt,name=file_count,json=fileCount,proto3" json:"file_count,omitempty"`
	Mode          MediaMode              `protobuf:"varint,3,opt,name=mode,proto3,enum=arisa.v1.MediaMode" json:"mode,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *SendMediaByChunkMetadata) Reset() {
	*x = SendMediaByChunkMetadata{}
	mi := &file_arisa_proto_msgTypes[7]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SendMediaByChunkMetadata) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SendMediaByChunkMetadata) ProtoMessage() {}

func (x *SendMediaByChunkMetadata) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[7]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*SendMediaByChunkMetadata) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{7}
}

func (x *SendMediaByChunkMetadata) GetChannelId() int64 {
	if x != nil {
		return x.ChannelId
	}
	return 0
}

func (x *SendMediaByChunkMetadata) GetFileCount() uint32 {
	if x != nil {
		return x.FileCount
	}
	return 0
}

func (x *SendMediaByChunkMetadata) GetMode() MediaMode {
	if x != nil {
		return x.Mode
	}
	return MediaMode_MEDIA_MODE_SINGLE
}

type MediaFileMetadata struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	FileName      string                 `protobuf:"bytes,1,opt,name=file_name,json=fileName,proto3" json:"file_name,omitempty"`
	FileSize      uint64                 `protobuf:"varint,2,opt,name=file_size,json=fileSize,proto3" json:"file_size,omitempty"`
	ContentType   string                 `protobuf:"bytes,3,opt,name=content_type,json=contentType,proto3" json:"content_type,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *MediaFileMetadata) Reset() {
	*x = MediaFileMetadata{}
	mi := &file_arisa_proto_msgTypes[8]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *MediaFileMetadata) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*MediaFileMetadata) ProtoMessage() {}

func (x *MediaFileMetadata) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[8]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*MediaFileMetadata) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{8}
}

func (x *MediaFileMetadata) GetFileName() string {
	if x != nil {
		return x.FileName
	}
	return ""
}

func (x *MediaFileMetadata) GetFileSize() uint64 {
	if x != nil {
		return x.FileSize
	}
	return 0
}

func (x *MediaFileMetadata) GetContentType() string {
	if x != nil {
		return x.ContentType
	}
	return ""
}

type GetUserRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	ChannelId     int64                  `protobuf:"varint,1,opt,name=channel_id,json=channelId,proto3" json:"channel_id,omitempty"`
	UserId        int64                  `protobuf:"varint,2,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetUserRequest) Reset() {
	*x = GetUserRequest{}
	mi := &file_arisa_proto_msgTypes[9]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetUserRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetUserRequest) ProtoMessage() {}

func (x *GetUserRequest) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[9]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetUserRequest) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{9}
}

func (x *GetUserRequest) GetChannelId() int64 {
	if x != nil {
		return x.ChannelId
	}
	return 0
}

func (x *GetUserRequest) GetUserId() int64 {
	if x != nil {
		return x.UserId
	}
	return 0
}

type GetUsersRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	ChannelId     int64                  `protobuf:"varint,1,opt,name=channel_id,json=channelId,proto3" json:"channel_id,omitempty"`
	UserIds       []int64                `protobuf:"varint,2,rep,packed,name=user_ids,json=userIds,proto3" json:"user_ids,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetUsersRequest) Reset() {
	*x = GetUsersRequest{}
	mi := &file_arisa_proto_msgTypes[10]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetUsersRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetUsersRequest) ProtoMessage() {}

func (x *GetUsersRequest) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[10]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetUsersRequest) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{10}
}

func (x *GetUsersRequest) GetChannelId() int64 {
	if x != nil {
		return x.ChannelId
	}
	return 0
}

func (x *GetUsersRequest) GetUserIds() []int64 {
	if x != nil {
		return x.UserIds
	}
	return nil
}

type GetUsersResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Members       []*Member              `protobuf:"bytes,1,rep,name=members,proto3" json:"members,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetUsersResponse) Reset() {
	*x = GetUsersResponse{}
	mi := &file_arisa_proto_msgTypes[11]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetUsersResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetUsersResponse) ProtoMessage() {}

func (x *GetUsersResponse) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[11]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetUsersResponse) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{11}
}

func (x *GetUsersResponse) GetMembers() []*Member {
	if x != nil {
		return x.Members
	}
	return nil
}

type GetChannelRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	ChannelId     int64                  `protobuf:"varint,1,opt,name=channel_id,json=channelId,proto3" json:"channel_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetChannelRequest) Reset() {
	*x = GetChannelRequest{}
	mi := &file_arisa_proto_msgTypes[12]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetChannelRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetChannelRequest) ProtoMessage() {}

func (x *GetChannelRequest) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[12]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetChannelRequest) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{12}
}

func (x *GetChannelRequest) GetChannelId() int64 {
	if x != nil {
		return x.ChannelId
	}
	return 0
}

type GetMessageRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	ChannelId     int64                  `protobuf:"varint,1,opt,name=channel_id,json=channelId,proto3" json:"channel_id,omitempty"`
	MessageId     int64                  `protobuf:"varint,2,opt,name=message_id,json=messageId,proto3" json:"message_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetMessageRequest) Reset() {
	*x = GetMessageRequest{}
	mi := &file_arisa_proto_msgTypes[13]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetMessageRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetMessageRequest) ProtoMessage() {}

func (x *GetMessageRequest) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[13]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetMessageRequest) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{13}
}

func (x *GetMessageRequest) GetChannelId() int64 {
	if x != nil {
		return x.ChannelId
	}
	return 0
}

func (x *GetMessageRequest) GetMessageId() int64 {
	if x != nil {
		return x.MessageId
	}
	return 0
}

type GetMessagesRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	ChannelId     int64                  `protobuf:"varint,1,opt,name=channel_id,json=channelId,proto3" json:"channel_id,omitempty"`
	MessageIds    []int64                `protobuf:"varint,2,rep,packed,name=message_ids,json=messageIds,proto3" json:"message_ids,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetMessagesRequest) Reset() {
	*x = GetMessagesRequest{}
	mi := &file_arisa_proto_msgTypes[14]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetMessagesRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetMessagesRequest) ProtoMessage() {}

func (x *GetMessagesRequest) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[14]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetMessagesRequest) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{14}
}

func (x *GetMessagesRequest) GetChannelId() int64 {
	if x != nil {
		return x.ChannelId
	}
	return 0
}

func (x *GetMessagesRequest) GetMessageIds() []int64 {
	if x != nil {
		return x.MessageIds
	}
	return nil
}

type GetMessagesResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Events        []*Event               `protobuf:"bytes,1,rep,name=events,proto3" json:"events,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetMessagesResponse) Reset() {
	*x = GetMessagesResponse{}
	mi := &file_arisa_proto_msgTypes[15]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetMessagesResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetMessagesResponse) ProtoMessage() {}

func (x *GetMessagesResponse) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[15]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetMessagesResponse) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{15}
}

func (x *GetMessagesResponse) GetEvents() []*Event {
	if x != nil {
		return x.Events
	}
	return nil
}

type GetChannelMembersRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	ChannelId     int64                  `protobuf:"varint,1,opt,name=channel_id,json=channelId,proto3" json:"channel_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetChannelMembersRequest) Reset() {
	*x = GetChannelMembersRequest{}
	mi := &file_arisa_proto_msgTypes[16]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetChannelMembersRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetChannelMembersRequest) ProtoMessage() {}

func (x *GetChannelMembersRequest) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[16]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetChannelMembersRequest) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{16}
}

func (x *GetChannelMembersRequest) GetChannelId() int64 {
	if x != nil {
		return x.ChannelId
	}
	return 0
}

type RawQueryRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Sql           string                 `protobuf:"bytes,1,opt,name=sql,proto3" json:"sql,omitempty"`
	Limit         *uint32                `protobuf:"varint,2,opt,name=limit,proto3,oneof" json:"limit,omitempty"`
	ParamsJson    string                 `protobuf:"bytes,3,opt,name=params_json,json=paramsJson,proto3" json:"params_json,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *RawQueryRequest) Reset() {
	*x = RawQueryRequest{}
	mi := &file_arisa_proto_msgTypes[17]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RawQueryRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RawQueryRequest) ProtoMessage() {}

func (x *RawQueryRequest) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[17]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*RawQueryRequest) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{17}
}

func (x *RawQueryRequest) GetSql() string {
	if x != nil {
		return x.Sql
	}
	return ""
}

func (x *RawQueryRequest) GetLimit() uint32 {
	if x != nil && x.Limit != nil {
		return *x.Limit
	}
	return 0
}

func (x *RawQueryRequest) GetParamsJson() string {
	if x != nil {
		return x.ParamsJson
	}
	return ""
}

type RawQueryResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	RowsJson      []string               `protobuf:"bytes,1,rep,name=rows_json,json=rowsJson,proto3" json:"rows_json,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *RawQueryResponse) Reset() {
	*x = RawQueryResponse{}
	mi := &file_arisa_proto_msgTypes[18]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RawQueryResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RawQueryResponse) ProtoMessage() {}

func (x *RawQueryResponse) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[18]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*RawQueryResponse) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{18}
}

func (x *RawQueryResponse) GetRowsJson() []string {
	if x != nil {
		return x.RowsJson
	}
	return nil
}

type DecryptRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Ciphertext    string                 `protobuf:"bytes,1,opt,name=ciphertext,proto3" json:"ciphertext,omitempty"`
	Enc           uint32                 `protobuf:"varint,2,opt,name=enc,proto3" json:"enc,omitempty"`
	UserId        *int64                 `protobuf:"varint,3,opt,name=user_id,json=userId,proto3,oneof" json:"user_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *DecryptRequest) Reset() {
	*x = DecryptRequest{}
	mi := &file_arisa_proto_msgTypes[19]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *DecryptRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*DecryptRequest) ProtoMessage() {}

func (x *DecryptRequest) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[19]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*DecryptRequest) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{19}
}

func (x *DecryptRequest) GetCiphertext() string {
	if x != nil {
		return x.Ciphertext
	}
	return ""
}

func (x *DecryptRequest) GetEnc() uint32 {
	if x != nil {
		return x.Enc
	}
	return 0
}

func (x *DecryptRequest) GetUserId() int64 {
	if x != nil && x.UserId != nil {
		return *x.UserId
	}
	return 0
}

type DecryptResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Plaintext     string                 `protobuf:"bytes,1,opt,name=plaintext,proto3" json:"plaintext,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *DecryptResponse) Reset() {
	*x = DecryptResponse{}
	mi := &file_arisa_proto_msgTypes[20]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *DecryptResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*DecryptResponse) ProtoMessage() {}

func (x *DecryptResponse) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[20]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*DecryptResponse) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{20}
}

func (x *DecryptResponse) GetPlaintext() string {
	if x != nil {
		return x.Plaintext
	}
	return ""
}

type Credential struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	AccessToken   string                 `protobuf:"bytes,1,opt,name=access_token,json=accessToken,proto3" json:"access_token,omitempty"`
	RefreshToken  string                 `protobuf:"bytes,2,opt,name=refresh_token,json=refreshToken,proto3" json:"refresh_token,omitempty"`
	DeviceUuid    string                 `protobuf:"bytes,3,opt,name=device_uuid,json=deviceUuid,proto3" json:"device_uuid,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *Credential) Reset() {
	*x = Credential{}
	mi := &file_arisa_proto_msgTypes[21]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Credential) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Credential) ProtoMessage() {}

func (x *Credential) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[21]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*Credential) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{21}
}

func (x *Credential) GetAccessToken() string {
	if x != nil {
		return x.AccessToken
	}
	return ""
}

func (x *Credential) GetRefreshToken() string {
	if x != nil {
		return x.RefreshToken
	}
	return ""
}

func (x *Credential) GetDeviceUuid() string {
	if x != nil {
		return x.DeviceUuid
	}
	return ""
}

type Channel struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            int64                  `protobuf:"varint,1,opt,name=id,proto3" json:"id,omitempty"`
	ChannelType   string                 `protobuf:"bytes,2,opt,name=channel_type,json=channelType,proto3" json:"channel_type,omitempty"`
	Name          *string                `protobuf:"bytes,3,opt,name=name,proto3,oneof" json:"name,omitempty"`
	PrivateName   *string                `protobuf:"bytes,4,opt,name=private_name,json=privateName,proto3,oneof" json:"private_name,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *Channel) Reset() {
	*x = Channel{}
	mi := &file_arisa_proto_msgTypes[22]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Channel) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Channel) ProtoMessage() {}

func (x *Channel) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[22]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*Channel) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{22}
}

func (x *Channel) GetId() int64 {
	if x != nil {
		return x.Id
	}
	return 0
}

func (x *Channel) GetChannelType() string {
	if x != nil {
		return x.ChannelType
	}
	return ""
}

func (x *Channel) GetName() string {
	if x != nil && x.Name != nil {
		return *x.Name
	}
	return ""
}

func (x *Channel) GetPrivateName() string {
	if x != nil && x.PrivateName != nil {
		return *x.PrivateName
	}
	return ""
}

type ChannelMembers struct {
	state           protoimpl.MessageState `protogen:"open.v1"`
	ChannelId       int64                  `protobuf:"varint,1,opt,name=channel_id,json=channelId,proto3" json:"channel_id,omitempty"`
	ActiveMemberIds []int64                `protobuf:"varint,2,rep,packed,name=active_member_ids,json=activeMemberIds,proto3" json:"active_member_ids,omitempty"`
	unknownFields   protoimpl.UnknownFields
	sizeCache       protoimpl.SizeCache
}

func (x *ChannelMembers) Reset() {
	*x = ChannelMembers{}
	mi := &file_arisa_proto_msgTypes[23]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ChannelMembers) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ChannelMembers) ProtoMessage() {}

func (x *ChannelMembers) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[23]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ChannelMembers) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{23}
}

func (x *ChannelMembers) GetChannelId() int64 {
	if x != nil {
		return x.ChannelId
	}
	return 0
}

func (x *ChannelMembers) GetActiveMemberIds() []int64 {
	if x != nil {
		return x.ActiveMemberIds
	}
	return nil
}

type Member struct {
	state           protoimpl.MessageState  `protogen:"open.v1"`
	Id              int64                   `protobuf:"varint,1,opt,name=id,proto3" json:"id,omitempty"`
	IsMine          bool                    `protobuf:"varint,2,opt,name=is_mine,json=isMine,proto3" json:"is_mine,omitempty"`
	Nickname        string                  `protobuf:"bytes,3,opt,name=nickname,proto3" json:"nickname,omitempty"`
	ProfileImageUrl *string                 `protobuf:"bytes,4,opt,name=profile_image_url,json=profileImageUrl,proto3,oneof" json:"profile_image_url,omitempty"`
	OpenChannel     *OpenChannelMemberExtra `protobuf:"bytes,5,opt,name=open_channel,json=openChannel,proto3,oneof" json:"open_channel,omitempty"`
	unknownFields   protoimpl.UnknownFields
	sizeCache       protoimpl.SizeCache
}

func (x *Member) Reset() {
	*x = Member{}
	mi := &file_arisa_proto_msgTypes[24]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Member) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Member) ProtoMessage() {}

func (x *Member) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[24]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*Member) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{24}
}

func (x *Member) GetId() int64 {
	if x != nil {
		return x.Id
	}
	return 0
}

func (x *Member) GetIsMine() bool {
	if x != nil {
		return x.IsMine
	}
	return false
}

func (x *Member) GetNickname() string {
	if x != nil {
		return x.Nickname
	}
	return ""
}

func (x *Member) GetProfileImageUrl() string {
	if x != nil && x.ProfileImageUrl != nil {
		return *x.ProfileImageUrl
	}
	return ""
}

func (x *Member) GetOpenChannel() *OpenChannelMemberExtra {
	if x != nil {
		return x.OpenChannel
	}
	return nil
}

type OpenChannelMemberExtra struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	ProfileType    ProfileType            `protobuf:"varint,1,opt,name=profile_type,json=profileType,proto3,enum=arisa.v1.ProfileType" json:"profile_type,omitempty"`
	LinkMemberType LinkMemberType         `protobuf:"varint,2,opt,name=link_member_type,json=linkMemberType,proto3,enum=arisa.v1.LinkMemberType" json:"link_member_type,omitempty"`
	ProfileLinkId  int64                  `protobuf:"varint,3,opt,name=profile_link_id,json=profileLinkId,proto3" json:"profile_link_id,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *OpenChannelMemberExtra) Reset() {
	*x = OpenChannelMemberExtra{}
	mi := &file_arisa_proto_msgTypes[25]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *OpenChannelMemberExtra) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*OpenChannelMemberExtra) ProtoMessage() {}

func (x *OpenChannelMemberExtra) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[25]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*OpenChannelMemberExtra) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{25}
}

func (x *OpenChannelMemberExtra) GetProfileType() ProfileType {
	if x != nil {
		return x.ProfileType
	}
	return ProfileType_PROFILE_TYPE_UNKNOWN
}

func (x *OpenChannelMemberExtra) GetLinkMemberType() LinkMemberType {
	if x != nil {
		return x.LinkMemberType
	}
	return LinkMemberType_LINK_MEMBER_TYPE_UNKNOWN
}

func (x *OpenChannelMemberExtra) GetProfileLinkId() int64 {
	if x != nil {
		return x.ProfileLinkId
	}
	return 0
}

type MessageRevision struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Revision      int64                  `protobuf:"varint,1,opt,name=revision,proto3" json:"revision,omitempty"`
	Message       string                 `protobuf:"bytes,2,opt,name=message,proto3" json:"message,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *MessageRevision) Reset() {
	*x = MessageRevision{}
	mi := &file_arisa_proto_msgTypes[26]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *MessageRevision) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*MessageRevision) ProtoMessage() {}

func (x *MessageRevision) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[26]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*MessageRevision) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{26}
}

func (x *MessageRevision) GetRevision() int64 {
	if x != nil {
		return x.Revision
	}
	return 0
}

func (x *MessageRevision) GetMessage() string {
	if x != nil {
		return x.Message
	}
	return ""
}

type MessageEvent struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	MessageId      int64                  `protobuf:"varint,1,opt,name=message_id,json=messageId,proto3" json:"message_id,omitempty"`
	ThreadId       *int64                 `protobuf:"varint,2,opt,name=thread_id,json=threadId,proto3,oneof" json:"thread_id,omitempty"`
	Scope          MessageScope           `protobuf:"varint,3,opt,name=scope,proto3,enum=arisa.v1.MessageScope" json:"scope,omitempty"`
	MessageType    int32                  `protobuf:"varint,4,opt,name=message_type,json=messageType,proto3" json:"message_type,omitempty"`
	Channel        *Channel               `protobuf:"bytes,5,opt,name=channel,proto3" json:"channel,omitempty"`
	Author         *Member                `protobuf:"bytes,6,opt,name=author,proto3,oneof" json:"author,omitempty"`
	Message        string                 `protobuf:"bytes,7,opt,name=message,proto3" json:"message,omitempty"`
	AttachmentJson string                 `protobuf:"bytes,8,opt,name=attachment_json,json=attachmentJson,proto3" json:"attachment_json,omitempty"`
	ModifyLog      []*MessageRevision     `protobuf:"bytes,9,rep,name=modify_log,json=modifyLog,proto3" json:"modify_log,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *MessageEvent) Reset() {
	*x = MessageEvent{}
	mi := &file_arisa_proto_msgTypes[27]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *MessageEvent) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*MessageEvent) ProtoMessage() {}

func (x *MessageEvent) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[27]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*MessageEvent) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{27}
}

func (x *MessageEvent) GetMessageId() int64 {
	if x != nil {
		return x.MessageId
	}
	return 0
}

func (x *MessageEvent) GetThreadId() int64 {
	if x != nil && x.ThreadId != nil {
		return *x.ThreadId
	}
	return 0
}

func (x *MessageEvent) GetScope() MessageScope {
	if x != nil {
		return x.Scope
	}
	return MessageScope_MESSAGE_SCOPE_UNKNOWN
}

func (x *MessageEvent) GetMessageType() int32 {
	if x != nil {
		return x.MessageType
	}
	return 0
}

func (x *MessageEvent) GetChannel() *Channel {
	if x != nil {
		return x.Channel
	}
	return nil
}

func (x *MessageEvent) GetAuthor() *Member {
	if x != nil {
		return x.Author
	}
	return nil
}

func (x *MessageEvent) GetMessage() string {
	if x != nil {
		return x.Message
	}
	return ""
}

func (x *MessageEvent) GetAttachmentJson() string {
	if x != nil {
		return x.AttachmentJson
	}
	return ""
}

func (x *MessageEvent) GetModifyLog() []*MessageRevision {
	if x != nil {
		return x.ModifyLog
	}
	return nil
}

type FeedUser struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            int64                  `protobuf:"varint,1,opt,name=id,proto3" json:"id,omitempty"`
	Nickname      string                 `protobuf:"bytes,2,opt,name=nickname,proto3" json:"nickname,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *FeedUser) Reset() {
	*x = FeedUser{}
	mi := &file_arisa_proto_msgTypes[28]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *FeedUser) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*FeedUser) ProtoMessage() {}

func (x *FeedUser) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[28]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*FeedUser) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{28}
}

func (x *FeedUser) GetId() int64 {
	if x != nil {
		return x.Id
	}
	return 0
}

func (x *FeedUser) GetNickname() string {
	if x != nil {
		return x.Nickname
	}
	return ""
}

type FeedUserJoined struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	JoinedUsers   []*FeedUser            `protobuf:"bytes,1,rep,name=joined_users,json=joinedUsers,proto3" json:"joined_users,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *FeedUserJoined) Reset() {
	*x = FeedUserJoined{}
	mi := &file_arisa_proto_msgTypes[29]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *FeedUserJoined) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*FeedUserJoined) ProtoMessage() {}

func (x *FeedUserJoined) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[29]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*FeedUserJoined) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{29}
}

func (x *FeedUserJoined) GetJoinedUsers() []*FeedUser {
	if x != nil {
		return x.JoinedUsers
	}
	return nil
}

type FeedUserLeft struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	LeftMember    *FeedUser              `protobuf:"bytes,1,opt,name=left_member,json=leftMember,proto3" json:"left_member,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *FeedUserLeft) Reset() {
	*x = FeedUserLeft{}
	mi := &file_arisa_proto_msgTypes[30]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *FeedUserLeft) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*FeedUserLeft) ProtoMessage() {}

func (x *FeedUserLeft) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[30]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*FeedUserLeft) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{30}
}

func (x *FeedUserLeft) GetLeftMember() *FeedUser {
	if x != nil {
		return x.LeftMember
	}
	return nil
}

type FeedUserKicked struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	KickedUser    *FeedUser              `protobuf:"bytes,1,opt,name=kicked_user,json=kickedUser,proto3" json:"kicked_user,omitempty"`
	KickedBy      *Member                `protobuf:"bytes,2,opt,name=kicked_by,json=kickedBy,proto3" json:"kicked_by,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *FeedUserKicked) Reset() {
	*x = FeedUserKicked{}
	mi := &file_arisa_proto_msgTypes[31]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *FeedUserKicked) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*FeedUserKicked) ProtoMessage() {}

func (x *FeedUserKicked) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[31]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*FeedUserKicked) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{31}
}

func (x *FeedUserKicked) GetKickedUser() *FeedUser {
	if x != nil {
		return x.KickedUser
	}
	return nil
}

func (x *FeedUserKicked) GetKickedBy() *Member {
	if x != nil {
		return x.KickedBy
	}
	return nil
}

type FeedMessageDeleted struct {
	state           protoimpl.MessageState `protogen:"open.v1"`
	MessageId       int64                  `protobuf:"varint,1,opt,name=message_id,json=messageId,proto3" json:"message_id,omitempty"`
	PreviousMessage *MessageEvent          `protobuf:"bytes,2,opt,name=previous_message,json=previousMessage,proto3,oneof" json:"previous_message,omitempty"`
	unknownFields   protoimpl.UnknownFields
	sizeCache       protoimpl.SizeCache
}

func (x *FeedMessageDeleted) Reset() {
	*x = FeedMessageDeleted{}
	mi := &file_arisa_proto_msgTypes[32]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *FeedMessageDeleted) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*FeedMessageDeleted) ProtoMessage() {}

func (x *FeedMessageDeleted) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[32]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*FeedMessageDeleted) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{32}
}

func (x *FeedMessageDeleted) GetMessageId() int64 {
	if x != nil {
		return x.MessageId
	}
	return 0
}

func (x *FeedMessageDeleted) GetPreviousMessage() *MessageEvent {
	if x != nil {
		return x.PreviousMessage
	}
	return nil
}

type FeedMessageChanged struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	MessageId      int64                  `protobuf:"varint,1,opt,name=message_id,json=messageId,proto3" json:"message_id,omitempty"`
	TargetRevision int64                  `protobuf:"varint,2,opt,name=target_revision,json=targetRevision,proto3" json:"target_revision,omitempty"`
	Message        *MessageEvent          `protobuf:"bytes,3,opt,name=message,proto3,oneof" json:"message,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *FeedMessageChanged) Reset() {
	*x = FeedMessageChanged{}
	mi := &file_arisa_proto_msgTypes[33]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *FeedMessageChanged) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*FeedMessageChanged) ProtoMessage() {}

func (x *FeedMessageChanged) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[33]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*FeedMessageChanged) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{33}
}

func (x *FeedMessageChanged) GetMessageId() int64 {
	if x != nil {
		return x.MessageId
	}
	return 0
}

func (x *FeedMessageChanged) GetTargetRevision() int64 {
	if x != nil {
		return x.TargetRevision
	}
	return 0
}

func (x *FeedMessageChanged) GetMessage() *MessageEvent {
	if x != nil {
		return x.Message
	}
	return nil
}

type FeedMessageHidden struct {
	state            protoimpl.MessageState `protogen:"open.v1"`
	MessageIds       []int64                `protobuf:"varint,1,rep,packed,name=message_ids,json=messageIds,proto3" json:"message_ids,omitempty"`
	PreviousMessages []*MessageEvent        `protobuf:"bytes,2,rep,name=previous_messages,json=previousMessages,proto3" json:"previous_messages,omitempty"`
	unknownFields    protoimpl.UnknownFields
	sizeCache        protoimpl.SizeCache
}

func (x *FeedMessageHidden) Reset() {
	*x = FeedMessageHidden{}
	mi := &file_arisa_proto_msgTypes[34]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *FeedMessageHidden) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*FeedMessageHidden) ProtoMessage() {}

func (x *FeedMessageHidden) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[34]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*FeedMessageHidden) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{34}
}

func (x *FeedMessageHidden) GetMessageIds() []int64 {
	if x != nil {
		return x.MessageIds
	}
	return nil
}

func (x *FeedMessageHidden) GetPreviousMessages() []*MessageEvent {
	if x != nil {
		return x.PreviousMessages
	}
	return nil
}

type FeedHostChanged struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	PreviousHost  *FeedUser              `protobuf:"bytes,1,opt,name=previous_host,json=previousHost,proto3" json:"previous_host,omitempty"`
	NewHost       *FeedUser              `protobuf:"bytes,2,opt,name=new_host,json=newHost,proto3" json:"new_host,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *FeedHostChanged) Reset() {
	*x = FeedHostChanged{}
	mi := &file_arisa_proto_msgTypes[35]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *FeedHostChanged) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*FeedHostChanged) ProtoMessage() {}

func (x *FeedHostChanged) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[35]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*FeedHostChanged) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{35}
}

func (x *FeedHostChanged) GetPreviousHost() *FeedUser {
	if x != nil {
		return x.PreviousHost
	}
	return nil
}

func (x *FeedHostChanged) GetNewHost() *FeedUser {
	if x != nil {
		return x.NewHost
	}
	return nil
}

type FeedModeratorAdded struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Member        *FeedUser              `protobuf:"bytes,1,opt,name=member,proto3" json:"member,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *FeedModeratorAdded) Reset() {
	*x = FeedModeratorAdded{}
	mi := &file_arisa_proto_msgTypes[36]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *FeedModeratorAdded) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*FeedModeratorAdded) ProtoMessage() {}

func (x *FeedModeratorAdded) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[36]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*FeedModeratorAdded) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{36}
}

func (x *FeedModeratorAdded) GetMember() *FeedUser {
	if x != nil {
		return x.Member
	}
	return nil
}

type FeedModeratorRemoved struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Member        *FeedUser              `protobuf:"bytes,1,opt,name=member,proto3" json:"member,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *FeedModeratorRemoved) Reset() {
	*x = FeedModeratorRemoved{}
	mi := &file_arisa_proto_msgTypes[37]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *FeedModeratorRemoved) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*FeedModeratorRemoved) ProtoMessage() {}

func (x *FeedModeratorRemoved) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[37]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*FeedModeratorRemoved) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{37}
}

func (x *FeedModeratorRemoved) GetMember() *FeedUser {
	if x != nil {
		return x.Member
	}
	return nil
}

type FeedManagerSpeakerMode struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Enabled       bool                   `protobuf:"varint,1,opt,name=enabled,proto3" json:"enabled,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *FeedManagerSpeakerMode) Reset() {
	*x = FeedManagerSpeakerMode{}
	mi := &file_arisa_proto_msgTypes[38]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *FeedManagerSpeakerMode) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*FeedManagerSpeakerMode) ProtoMessage() {}

func (x *FeedManagerSpeakerMode) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[38]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*FeedManagerSpeakerMode) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{38}
}

func (x *FeedManagerSpeakerMode) GetEnabled() bool {
	if x != nil {
		return x.Enabled
	}
	return false
}

type FeedOpenLinkDeleted struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *FeedOpenLinkDeleted) Reset() {
	*x = FeedOpenLinkDeleted{}
	mi := &file_arisa_proto_msgTypes[39]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *FeedOpenLinkDeleted) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*FeedOpenLinkDeleted) ProtoMessage() {}

func (x *FeedOpenLinkDeleted) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[39]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*FeedOpenLinkDeleted) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{39}
}

type FeedUnknown struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	RawJson       string                 `protobuf:"bytes,1,opt,name=raw_json,json=rawJson,proto3" json:"raw_json,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *FeedUnknown) Reset() {
	*x = FeedUnknown{}
	mi := &file_arisa_proto_msgTypes[40]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *FeedUnknown) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*FeedUnknown) ProtoMessage() {}

func (x *FeedUnknown) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[40]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*FeedUnknown) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{40}
}

func (x *FeedUnknown) GetRawJson() string {
	if x != nil {
		return x.RawJson
	}
	return ""
}

type FeedPayload struct {
	state protoimpl.MessageState `protogen:"open.v1"`

	Value         isFeedPayload_Value `protobuf_oneof:"value"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *FeedPayload) Reset() {
	*x = FeedPayload{}
	mi := &file_arisa_proto_msgTypes[41]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *FeedPayload) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*FeedPayload) ProtoMessage() {}

func (x *FeedPayload) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[41]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*FeedPayload) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{41}
}

func (x *FeedPayload) GetValue() isFeedPayload_Value {
	if x != nil {
		return x.Value
	}
	return nil
}

func (x *FeedPayload) GetUserJoined() *FeedUserJoined {
	if x != nil {
		if x, ok := x.Value.(*FeedPayload_UserJoined); ok {
			return x.UserJoined
		}
	}
	return nil
}

func (x *FeedPayload) GetUserLeft() *FeedUserLeft {
	if x != nil {
		if x, ok := x.Value.(*FeedPayload_UserLeft); ok {
			return x.UserLeft
		}
	}
	return nil
}

func (x *FeedPayload) GetUserKicked() *FeedUserKicked {
	if x != nil {
		if x, ok := x.Value.(*FeedPayload_UserKicked); ok {
			return x.UserKicked
		}
	}
	return nil
}

func (x *FeedPayload) GetMessageDeleted() *FeedMessageDeleted {
	if x != nil {
		if x, ok := x.Value.(*FeedPayload_MessageDeleted); ok {
			return x.MessageDeleted
		}
	}
	return nil
}

func (x *FeedPayload) GetMessageChanged() *FeedMessageChanged {
	if x != nil {
		if x, ok := x.Value.(*FeedPayload_MessageChanged); ok {
			return x.MessageChanged
		}
	}
	return nil
}

func (x *FeedPayload) GetMessageHidden() *FeedMessageHidden {
	if x != nil {
		if x, ok := x.Value.(*FeedPayload_MessageHidden); ok {
			return x.MessageHidden
		}
	}
	return nil
}

func (x *FeedPayload) GetHostChanged() *FeedHostChanged {
	if x != nil {
		if x, ok := x.Value.(*FeedPayload_HostChanged); ok {
			return x.HostChanged
		}
	}
	return nil
}

func (x *FeedPayload) GetModeratorAdded() *FeedModeratorAdded {
	if x != nil {
		if x, ok := x.Value.(*FeedPayload_ModeratorAdded); ok {
			return x.ModeratorAdded
		}
	}
	return nil
}

func (x *FeedPayload) GetModeratorRemoved() *FeedModeratorRemoved {
	if x != nil {
		if x, ok := x.Value.(*FeedPayload_ModeratorRemoved); ok {
			return x.ModeratorRemoved
		}
	}
	return nil
}

func (x *FeedPayload) GetManagerSpeakerMode() *FeedManagerSpeakerMode {
	if x != nil {
		if x, ok := x.Value.(*FeedPayload_ManagerSpeakerMode); ok {
			return x.ManagerSpeakerMode
		}
	}
	return nil
}

func (x *FeedPayload) GetOpenLinkDeleted() *FeedOpenLinkDeleted {
	if x != nil {
		if x, ok := x.Value.(*FeedPayload_OpenLinkDeleted); ok {
			return x.OpenLinkDeleted
		}
	}
	return nil
}

func (x *FeedPayload) GetUnknown() *FeedUnknown {
	if x != nil {
		if x, ok := x.Value.(*FeedPayload_Unknown); ok {
			return x.Unknown
		}
	}
	return nil
}

type isFeedPayload_Value interface {
	isFeedPayload_Value()
}

type FeedPayload_UserJoined struct {
	UserJoined *FeedUserJoined `protobuf:"bytes,1,opt,name=user_joined,json=userJoined,proto3,oneof"`
}

type FeedPayload_UserLeft struct {
	UserLeft *FeedUserLeft `protobuf:"bytes,2,opt,name=user_left,json=userLeft,proto3,oneof"`
}

type FeedPayload_UserKicked struct {
	UserKicked *FeedUserKicked `protobuf:"bytes,3,opt,name=user_kicked,json=userKicked,proto3,oneof"`
}

type FeedPayload_MessageDeleted struct {
	MessageDeleted *FeedMessageDeleted `protobuf:"bytes,4,opt,name=message_deleted,json=messageDeleted,proto3,oneof"`
}

type FeedPayload_MessageChanged struct {
	MessageChanged *FeedMessageChanged `protobuf:"bytes,5,opt,name=message_changed,json=messageChanged,proto3,oneof"`
}

type FeedPayload_MessageHidden struct {
	MessageHidden *FeedMessageHidden `protobuf:"bytes,6,opt,name=message_hidden,json=messageHidden,proto3,oneof"`
}

type FeedPayload_HostChanged struct {
	HostChanged *FeedHostChanged `protobuf:"bytes,7,opt,name=host_changed,json=hostChanged,proto3,oneof"`
}

type FeedPayload_ModeratorAdded struct {
	ModeratorAdded *FeedModeratorAdded `protobuf:"bytes,8,opt,name=moderator_added,json=moderatorAdded,proto3,oneof"`
}

type FeedPayload_ModeratorRemoved struct {
	ModeratorRemoved *FeedModeratorRemoved `protobuf:"bytes,9,opt,name=moderator_removed,json=moderatorRemoved,proto3,oneof"`
}

type FeedPayload_ManagerSpeakerMode struct {
	ManagerSpeakerMode *FeedManagerSpeakerMode `protobuf:"bytes,10,opt,name=manager_speaker_mode,json=managerSpeakerMode,proto3,oneof"`
}

type FeedPayload_OpenLinkDeleted struct {
	OpenLinkDeleted *FeedOpenLinkDeleted `protobuf:"bytes,11,opt,name=open_link_deleted,json=openLinkDeleted,proto3,oneof"`
}

type FeedPayload_Unknown struct {
	Unknown *FeedUnknown `protobuf:"bytes,12,opt,name=unknown,proto3,oneof"`
}

func (*FeedPayload_UserJoined) isFeedPayload_Value() {}

func (*FeedPayload_UserLeft) isFeedPayload_Value() {}

func (*FeedPayload_UserKicked) isFeedPayload_Value() {}

func (*FeedPayload_MessageDeleted) isFeedPayload_Value() {}

func (*FeedPayload_MessageChanged) isFeedPayload_Value() {}

func (*FeedPayload_MessageHidden) isFeedPayload_Value() {}

func (*FeedPayload_HostChanged) isFeedPayload_Value() {}

func (*FeedPayload_ModeratorAdded) isFeedPayload_Value() {}

func (*FeedPayload_ModeratorRemoved) isFeedPayload_Value() {}

func (*FeedPayload_ManagerSpeakerMode) isFeedPayload_Value() {}

func (*FeedPayload_OpenLinkDeleted) isFeedPayload_Value() {}

func (*FeedPayload_Unknown) isFeedPayload_Value() {}

type FeedEvent struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Channel       *Channel               `protobuf:"bytes,1,opt,name=channel,proto3" json:"channel,omitempty"`
	Feed          *FeedPayload           `protobuf:"bytes,2,opt,name=feed,proto3" json:"feed,omitempty"`
	Author        *Member                `protobuf:"bytes,3,opt,name=author,proto3,oneof" json:"author,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *FeedEvent) Reset() {
	*x = FeedEvent{}
	mi := &file_arisa_proto_msgTypes[42]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *FeedEvent) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*FeedEvent) ProtoMessage() {}

func (x *FeedEvent) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[42]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*FeedEvent) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{42}
}

func (x *FeedEvent) GetChannel() *Channel {
	if x != nil {
		return x.Channel
	}
	return nil
}

func (x *FeedEvent) GetFeed() *FeedPayload {
	if x != nil {
		return x.Feed
	}
	return nil
}

func (x *FeedEvent) GetAuthor() *Member {
	if x != nil {
		return x.Author
	}
	return nil
}

type Event struct {
	state protoimpl.MessageState `protogen:"open.v1"`

	Value         isEvent_Value `protobuf_oneof:"value"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *Event) Reset() {
	*x = Event{}
	mi := &file_arisa_proto_msgTypes[43]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Event) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Event) ProtoMessage() {}

func (x *Event) ProtoReflect() protoreflect.Message {
	mi := &file_arisa_proto_msgTypes[43]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*Event) Descriptor() ([]byte, []int) {
	return file_arisa_proto_rawDescGZIP(), []int{43}
}

func (x *Event) GetValue() isEvent_Value {
	if x != nil {
		return x.Value
	}
	return nil
}

func (x *Event) GetMessage() *MessageEvent {
	if x != nil {
		if x, ok := x.Value.(*Event_Message); ok {
			return x.Message
		}
	}
	return nil
}

func (x *Event) GetFeed() *FeedEvent {
	if x != nil {
		if x, ok := x.Value.(*Event_Feed); ok {
			return x.Feed
		}
	}
	return nil
}

type isEvent_Value interface {
	isEvent_Value()
}

type Event_Message struct {
	Message *MessageEvent `protobuf:"bytes,1,opt,name=message,proto3,oneof"`
}

type Event_Feed struct {
	Feed *FeedEvent `protobuf:"bytes,2,opt,name=feed,proto3,oneof"`
}

func (*Event_Message) isEvent_Value() {}

func (*Event_Feed) isEvent_Value() {}

var File_arisa_proto protoreflect.FileDescriptor

const file_arisa_proto_rawDesc = "" +
	"\n" +
	"\varisa.proto\x12\barisa.v1\x1a\x1bgoogle/protobuf/empty.proto\"\x18\n" +
	"\x16SubscribeEventsRequest\"w\n" +
	"\fReplyRequest\x12\x1d\n" +
	"\n" +
	"channel_id\x18\x01 \x01(\x03R\tchannelId\x12\x18\n" +
	"\amessage\x18\x02 \x01(\tR\amessage\x12 \n" +
	"\tthread_id\x18\x03 \x01(\x03H\x00R\bthreadId\x88\x01\x01B\f\n" +
	"\n" +
	"_thread_id\"0\n" +
	"\x0fMarkReadRequest\x12\x1d\n" +
	"\n" +
	"channel_id\x18\x01 \x01(\x03R\tchannelId\"4\n" +
	"\x13EnterChannelRequest\x12\x1d\n" +
	"\n" +
	"channel_id\x18\x01 \x01(\x03R\tchannelId\"U\n" +
	"\tMediaFile\x12\x17\n" +
	"\x04name\x18\x01 \x01(\tH\x00R\x04name\x88\x01\x01\x12\x12\n" +
	"\x04mime\x18\x02 \x01(\tR\x04mime\x12\x12\n" +
	"\x04data\x18\x03 \x01(\fR\x04dataB\a\n" +
	"\x05_name\"\x85\x01\n" +
	"\x10SendMediaRequest\x12\x1d\n" +
	"\n" +
	"channel_id\x18\x01 \x01(\x03R\tchannelId\x12'\n" +
	"\x04mode\x18\x02 \x01(\x0e2\x13.arisa.v1.MediaModeR\x04mode\x12)\n" +
	"\x05files\x18\x03 \x03(\v2\x13.arisa.v1.MediaFileR\x05files\"\xc2\x01\n" +
	"\x17SendMediaByChunkRequest\x12@\n" +
	"\bmetadata\x18\x01 \x01(\v2\".arisa.v1.SendMediaByChunkMetadataH\x00R\bmetadata\x12B\n" +
	"\rfile_metadata\x18\x02 \x01(\v2\x1b.arisa.v1.MediaFileMetadataH\x00R\ffileMetadata\x12\x16\n" +
	"\x05chunk\x18\x03 \x01(\fH\x00R\x05chunkB\t\n" +
	"\apayload\"\x81\x01\n" +
	"\x18SendMediaByChunkMetadata\x12\x1d\n" +
	"\n" +
	"channel_id\x18\x01 \x01(\x03R\tchannelId\x12\x1d\n" +
	"\n" +
	"file_count\x18\x02 \x01(\rR\tfileCount\x12'\n" +
	"\x04mode\x18\x03 \x01(\x0e2\x13.arisa.v1.MediaModeR\x04mode\"p\n" +
	"\x11MediaFileMetadata\x12\x1b\n" +
	"\tfile_name\x18\x01 \x01(\tR\bfileName\x12\x1b\n" +
	"\tfile_size\x18\x02 \x01(\x04R\bfileSize\x12!\n" +
	"\fcontent_type\x18\x03 \x01(\tR\vcontentType\"H\n" +
	"\x0eGetUserRequest\x12\x1d\n" +
	"\n" +
	"channel_id\x18\x01 \x01(\x03R\tchannelId\x12\x17\n" +
	"\auser_id\x18\x02 \x01(\x03R\x06userId\"K\n" +
	"\x0fGetUsersRequest\x12\x1d\n" +
	"\n" +
	"channel_id\x18\x01 \x01(\x03R\tchannelId\x12\x19\n" +
	"\buser_ids\x18\x02 \x03(\x03R\auserIds\">\n" +
	"\x10GetUsersResponse\x12*\n" +
	"\amembers\x18\x01 \x03(\v2\x10.arisa.v1.MemberR\amembers\"2\n" +
	"\x11GetChannelRequest\x12\x1d\n" +
	"\n" +
	"channel_id\x18\x01 \x01(\x03R\tchannelId\"Q\n" +
	"\x11GetMessageRequest\x12\x1d\n" +
	"\n" +
	"channel_id\x18\x01 \x01(\x03R\tchannelId\x12\x1d\n" +
	"\n" +
	"message_id\x18\x02 \x01(\x03R\tmessageId\"T\n" +
	"\x12GetMessagesRequest\x12\x1d\n" +
	"\n" +
	"channel_id\x18\x01 \x01(\x03R\tchannelId\x12\x1f\n" +
	"\vmessage_ids\x18\x02 \x03(\x03R\n" +
	"messageIds\">\n" +
	"\x13GetMessagesResponse\x12'\n" +
	"\x06events\x18\x01 \x03(\v2\x0f.arisa.v1.EventR\x06events\"9\n" +
	"\x18GetChannelMembersRequest\x12\x1d\n" +
	"\n" +
	"channel_id\x18\x01 \x01(\x03R\tchannelId\"i\n" +
	"\x0fRawQueryRequest\x12\x10\n" +
	"\x03sql\x18\x01 \x01(\tR\x03sql\x12\x19\n" +
	"\x05limit\x18\x02 \x01(\rH\x00R\x05limit\x88\x01\x01\x12\x1f\n" +
	"\vparams_json\x18\x03 \x01(\tR\n" +
	"paramsJsonB\b\n" +
	"\x06_limit\"/\n" +
	"\x10RawQueryResponse\x12\x1b\n" +
	"\trows_json\x18\x01 \x03(\tR\browsJson\"l\n" +
	"\x0eDecryptRequest\x12\x1e\n" +
	"\n" +
	"ciphertext\x18\x01 \x01(\tR\n" +
	"ciphertext\x12\x10\n" +
	"\x03enc\x18\x02 \x01(\rR\x03enc\x12\x1c\n" +
	"\auser_id\x18\x03 \x01(\x03H\x00R\x06userId\x88\x01\x01B\n" +
	"\n" +
	"\b_user_id\"/\n" +
	"\x0fDecryptResponse\x12\x1c\n" +
	"\tplaintext\x18\x01 \x01(\tR\tplaintext\"u\n" +
	"\n" +
	"Credential\x12!\n" +
	"\faccess_token\x18\x01 \x01(\tR\vaccessToken\x12#\n" +
	"\rrefresh_token\x18\x02 \x01(\tR\frefreshToken\x12\x1f\n" +
	"\vdevice_uuid\x18\x03 \x01(\tR\n" +
	"deviceUuid\"\x97\x01\n" +
	"\aChannel\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\x03R\x02id\x12!\n" +
	"\fchannel_type\x18\x02 \x01(\tR\vchannelType\x12\x17\n" +
	"\x04name\x18\x03 \x01(\tH\x00R\x04name\x88\x01\x01\x12&\n" +
	"\fprivate_name\x18\x04 \x01(\tH\x01R\vprivateName\x88\x01\x01B\a\n" +
	"\x05_nameB\x0f\n" +
	"\r_private_name\"[\n" +
	"\x0eChannelMembers\x12\x1d\n" +
	"\n" +
	"channel_id\x18\x01 \x01(\x03R\tchannelId\x12*\n" +
	"\x11active_member_ids\x18\x02 \x03(\x03R\x0factiveMemberIds\"\xef\x01\n" +
	"\x06Member\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\x03R\x02id\x12\x17\n" +
	"\ais_mine\x18\x02 \x01(\bR\x06isMine\x12\x1a\n" +
	"\bnickname\x18\x03 \x01(\tR\bnickname\x12/\n" +
	"\x11profile_image_url\x18\x04 \x01(\tH\x00R\x0fprofileImageUrl\x88\x01\x01\x12H\n" +
	"\fopen_channel\x18\x05 \x01(\v2 .arisa.v1.OpenChannelMemberExtraH\x01R\vopenChannel\x88\x01\x01B\x14\n" +
	"\x12_profile_image_urlB\x0f\n" +
	"\r_open_channel\"\xbe\x01\n" +
	"\x16OpenChannelMemberExtra\x128\n" +
	"\fprofile_type\x18\x01 \x01(\x0e2\x15.arisa.v1.ProfileTypeR\vprofileType\x12B\n" +
	"\x10link_member_type\x18\x02 \x01(\x0e2\x18.arisa.v1.LinkMemberTypeR\x0elinkMemberType\x12&\n" +
	"\x0fprofile_link_id\x18\x03 \x01(\x03R\rprofileLinkId\"G\n" +
	"\x0fMessageRevision\x12\x1a\n" +
	"\brevision\x18\x01 \x01(\x03R\brevision\x12\x18\n" +
	"\amessage\x18\x02 \x01(\tR\amessage\"\x92\x03\n" +
	"\fMessageEvent\x12\x1d\n" +
	"\n" +
	"message_id\x18\x01 \x01(\x03R\tmessageId\x12 \n" +
	"\tthread_id\x18\x02 \x01(\x03H\x00R\bthreadId\x88\x01\x01\x12,\n" +
	"\x05scope\x18\x03 \x01(\x0e2\x16.arisa.v1.MessageScopeR\x05scope\x12!\n" +
	"\fmessage_type\x18\x04 \x01(\x05R\vmessageType\x12+\n" +
	"\achannel\x18\x05 \x01(\v2\x11.arisa.v1.ChannelR\achannel\x12-\n" +
	"\x06author\x18\x06 \x01(\v2\x10.arisa.v1.MemberH\x01R\x06author\x88\x01\x01\x12\x18\n" +
	"\amessage\x18\a \x01(\tR\amessage\x12'\n" +
	"\x0fattachment_json\x18\b \x01(\tR\x0eattachmentJson\x128\n" +
	"\n" +
	"modify_log\x18\t \x03(\v2\x19.arisa.v1.MessageRevisionR\tmodifyLogB\f\n" +
	"\n" +
	"_thread_idB\t\n" +
	"\a_author\"6\n" +
	"\bFeedUser\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\x03R\x02id\x12\x1a\n" +
	"\bnickname\x18\x02 \x01(\tR\bnickname\"G\n" +
	"\x0eFeedUserJoined\x125\n" +
	"\fjoined_users\x18\x01 \x03(\v2\x12.arisa.v1.FeedUserR\vjoinedUsers\"C\n" +
	"\fFeedUserLeft\x123\n" +
	"\vleft_member\x18\x01 \x01(\v2\x12.arisa.v1.FeedUserR\n" +
	"leftMember\"t\n" +
	"\x0eFeedUserKicked\x123\n" +
	"\vkicked_user\x18\x01 \x01(\v2\x12.arisa.v1.FeedUserR\n" +
	"kickedUser\x12-\n" +
	"\tkicked_by\x18\x02 \x01(\v2\x10.arisa.v1.MemberR\bkickedBy\"\x90\x01\n" +
	"\x12FeedMessageDeleted\x12\x1d\n" +
	"\n" +
	"message_id\x18\x01 \x01(\x03R\tmessageId\x12F\n" +
	"\x10previous_message\x18\x02 \x01(\v2\x16.arisa.v1.MessageEventH\x00R\x0fpreviousMessage\x88\x01\x01B\x13\n" +
	"\x11_previous_message\"\x9f\x01\n" +
	"\x12FeedMessageChanged\x12\x1d\n" +
	"\n" +
	"message_id\x18\x01 \x01(\x03R\tmessageId\x12'\n" +
	"\x0ftarget_revision\x18\x02 \x01(\x03R\x0etargetRevision\x125\n" +
	"\amessage\x18\x03 \x01(\v2\x16.arisa.v1.MessageEventH\x00R\amessage\x88\x01\x01B\n" +
	"\n" +
	"\b_message\"y\n" +
	"\x11FeedMessageHidden\x12\x1f\n" +
	"\vmessage_ids\x18\x01 \x03(\x03R\n" +
	"messageIds\x12C\n" +
	"\x11previous_messages\x18\x02 \x03(\v2\x16.arisa.v1.MessageEventR\x10previousMessages\"y\n" +
	"\x0fFeedHostChanged\x127\n" +
	"\rprevious_host\x18\x01 \x01(\v2\x12.arisa.v1.FeedUserR\fpreviousHost\x12-\n" +
	"\bnew_host\x18\x02 \x01(\v2\x12.arisa.v1.FeedUserR\anewHost\"@\n" +
	"\x12FeedModeratorAdded\x12*\n" +
	"\x06member\x18\x01 \x01(\v2\x12.arisa.v1.FeedUserR\x06member\"B\n" +
	"\x14FeedModeratorRemoved\x12*\n" +
	"\x06member\x18\x01 \x01(\v2\x12.arisa.v1.FeedUserR\x06member\"2\n" +
	"\x16FeedManagerSpeakerMode\x12\x18\n" +
	"\aenabled\x18\x01 \x01(\bR\aenabled\"\x15\n" +
	"\x13FeedOpenLinkDeleted\"(\n" +
	"\vFeedUnknown\x12\x19\n" +
	"\braw_json\x18\x01 \x01(\tR\arawJson\"\xcd\x06\n" +
	"\vFeedPayload\x12;\n" +
	"\vuser_joined\x18\x01 \x01(\v2\x18.arisa.v1.FeedUserJoinedH\x00R\n" +
	"userJoined\x125\n" +
	"\tuser_left\x18\x02 \x01(\v2\x16.arisa.v1.FeedUserLeftH\x00R\buserLeft\x12;\n" +
	"\vuser_kicked\x18\x03 \x01(\v2\x18.arisa.v1.FeedUserKickedH\x00R\n" +
	"userKicked\x12G\n" +
	"\x0fmessage_deleted\x18\x04 \x01(\v2\x1c.arisa.v1.FeedMessageDeletedH\x00R\x0emessageDeleted\x12G\n" +
	"\x0fmessage_changed\x18\x05 \x01(\v2\x1c.arisa.v1.FeedMessageChangedH\x00R\x0emessageChanged\x12D\n" +
	"\x0emessage_hidden\x18\x06 \x01(\v2\x1b.arisa.v1.FeedMessageHiddenH\x00R\rmessageHidden\x12>\n" +
	"\fhost_changed\x18\a \x01(\v2\x19.arisa.v1.FeedHostChangedH\x00R\vhostChanged\x12G\n" +
	"\x0fmoderator_added\x18\b \x01(\v2\x1c.arisa.v1.FeedModeratorAddedH\x00R\x0emoderatorAdded\x12M\n" +
	"\x11moderator_removed\x18\t \x01(\v2\x1e.arisa.v1.FeedModeratorRemovedH\x00R\x10moderatorRemoved\x12T\n" +
	"\x14manager_speaker_mode\x18\n" +
	" \x01(\v2 .arisa.v1.FeedManagerSpeakerModeH\x00R\x12managerSpeakerMode\x12K\n" +
	"\x11open_link_deleted\x18\v \x01(\v2\x1d.arisa.v1.FeedOpenLinkDeletedH\x00R\x0fopenLinkDeleted\x121\n" +
	"\aunknown\x18\f \x01(\v2\x15.arisa.v1.FeedUnknownH\x00R\aunknownB\a\n" +
	"\x05value\"\x9d\x01\n" +
	"\tFeedEvent\x12+\n" +
	"\achannel\x18\x01 \x01(\v2\x11.arisa.v1.ChannelR\achannel\x12)\n" +
	"\x04feed\x18\x02 \x01(\v2\x15.arisa.v1.FeedPayloadR\x04feed\x12-\n" +
	"\x06author\x18\x03 \x01(\v2\x10.arisa.v1.MemberH\x00R\x06author\x88\x01\x01B\t\n" +
	"\a_author\"o\n" +
	"\x05Event\x122\n" +
	"\amessage\x18\x01 \x01(\v2\x16.arisa.v1.MessageEventH\x00R\amessage\x12)\n" +
	"\x04feed\x18\x02 \x01(\v2\x13.arisa.v1.FeedEventH\x00R\x04feedB\a\n" +
	"\x05value*;\n" +
	"\tMediaMode\x12\x15\n" +
	"\x11MEDIA_MODE_SINGLE\x10\x00\x12\x17\n" +
	"\x13MEDIA_MODE_MULTIPLE\x10\x01*p\n" +
	"\vProfileType\x12\x18\n" +
	"\x14PROFILE_TYPE_UNKNOWN\x10\x00\x12\x18\n" +
	"\x14PROFILE_TYPE_DEFAULT\x10\x01\x12\x16\n" +
	"\x12PROFILE_TYPE_KAKAO\x10\x02\x12\x15\n" +
	"\x11PROFILE_TYPE_OPEN\x10\x03*\xa0\x01\n" +
	"\x0eLinkMemberType\x12\x1c\n" +
	"\x18LINK_MEMBER_TYPE_UNKNOWN\x10\x00\x12\x19\n" +
	"\x15LINK_MEMBER_TYPE_HOST\x10\x01\x12\x1b\n" +
	"\x17LINK_MEMBER_TYPE_MEMBER\x10\x02\x12\x1e\n" +
	"\x1aLINK_MEMBER_TYPE_MODERATOR\x10\x03\x12\x18\n" +
	"\x14LINK_MEMBER_TYPE_BOT\x10\x04*u\n" +
	"\fMessageScope\x12\x19\n" +
	"\x15MESSAGE_SCOPE_UNKNOWN\x10\x00\x12\x19\n" +
	"\x15MESSAGE_SCOPE_CHANNEL\x10\x01\x12\x18\n" +
	"\x14MESSAGE_SCOPE_THREAD\x10\x02\x12\x15\n" +
	"\x11MESSAGE_SCOPE_ALL\x10\x032\xb4\b\n" +
	"\x05Arisa\x12=\n" +
	"\vHealthCheck\x12\x16.google.protobuf.Empty\x1a\x16.google.protobuf.Empty\x12F\n" +
	"\x0fSubscribeEvents\x12 .arisa.v1.SubscribeEventsRequest\x1a\x0f.arisa.v1.Event0\x01\x127\n" +
	"\x05Reply\x12\x16.arisa.v1.ReplyRequest\x1a\x16.google.protobuf.Empty\x12=\n" +
	"\bMarkRead\x12\x19.arisa.v1.MarkReadRequest\x1a\x16.google.protobuf.Empty\x12E\n" +
	"\fEnterChannel\x12\x1d.arisa.v1.EnterChannelRequest\x1a\x16.google.protobuf.Empty\x12?\n" +
	"\tSendMedia\x12\x1a.arisa.v1.SendMediaRequest\x1a\x16.google.protobuf.Empty\x12O\n" +
	"\x10SendMediaByChunk\x12!.arisa.v1.SendMediaByChunkRequest\x1a\x16.google.protobuf.Empty(\x01\x125\n" +
	"\aGetUser\x12\x18.arisa.v1.GetUserRequest\x1a\x10.arisa.v1.Member\x12A\n" +
	"\bGetUsers\x12\x19.arisa.v1.GetUsersRequest\x1a\x1a.arisa.v1.GetUsersResponse\x12<\n" +
	"\n" +
	"GetChannel\x12\x1b.arisa.v1.GetChannelRequest\x1a\x11.arisa.v1.Channel\x12:\n" +
	"\n" +
	"GetMessage\x12\x1b.arisa.v1.GetMessageRequest\x1a\x0f.arisa.v1.Event\x12J\n" +
	"\vGetMessages\x12\x1c.arisa.v1.GetMessagesRequest\x1a\x1d.arisa.v1.GetMessagesResponse\x12Q\n" +
	"\x11GetChannelMembers\x12\".arisa.v1.GetChannelMembersRequest\x1a\x18.arisa.v1.ChannelMembers\x12A\n" +
	"\bRawQuery\x12\x19.arisa.v1.RawQueryRequest\x1a\x1a.arisa.v1.RawQueryResponse\x12>\n" +
	"\aDecrypt\x12\x18.arisa.v1.DecryptRequest\x1a\x19.arisa.v1.DecryptResponse\x12=\n" +
	"\rGetCredential\x12\x16.google.protobuf.Empty\x1a\x14.arisa.v1.CredentialB\x1fZ\x1dgo-arisa/gen/arisa/v1;arisav1b\x06proto3"

var (
	file_arisa_proto_rawDescOnce sync.Once
	file_arisa_proto_rawDescData []byte
)

func file_arisa_proto_rawDescGZIP() []byte {
	file_arisa_proto_rawDescOnce.Do(func() {
		file_arisa_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_arisa_proto_rawDesc), len(file_arisa_proto_rawDesc)))
	})
	return file_arisa_proto_rawDescData
}

var file_arisa_proto_enumTypes = make([]protoimpl.EnumInfo, 4)
var file_arisa_proto_msgTypes = make([]protoimpl.MessageInfo, 44)
var file_arisa_proto_goTypes = []any{
	(MediaMode)(0),
	(ProfileType)(0),
	(LinkMemberType)(0),
	(MessageScope)(0),
	(*SubscribeEventsRequest)(nil),
	(*ReplyRequest)(nil),
	(*MarkReadRequest)(nil),
	(*EnterChannelRequest)(nil),
	(*MediaFile)(nil),
	(*SendMediaRequest)(nil),
	(*SendMediaByChunkRequest)(nil),
	(*SendMediaByChunkMetadata)(nil),
	(*MediaFileMetadata)(nil),
	(*GetUserRequest)(nil),
	(*GetUsersRequest)(nil),
	(*GetUsersResponse)(nil),
	(*GetChannelRequest)(nil),
	(*GetMessageRequest)(nil),
	(*GetMessagesRequest)(nil),
	(*GetMessagesResponse)(nil),
	(*GetChannelMembersRequest)(nil),
	(*RawQueryRequest)(nil),
	(*RawQueryResponse)(nil),
	(*DecryptRequest)(nil),
	(*DecryptResponse)(nil),
	(*Credential)(nil),
	(*Channel)(nil),
	(*ChannelMembers)(nil),
	(*Member)(nil),
	(*OpenChannelMemberExtra)(nil),
	(*MessageRevision)(nil),
	(*MessageEvent)(nil),
	(*FeedUser)(nil),
	(*FeedUserJoined)(nil),
	(*FeedUserLeft)(nil),
	(*FeedUserKicked)(nil),
	(*FeedMessageDeleted)(nil),
	(*FeedMessageChanged)(nil),
	(*FeedMessageHidden)(nil),
	(*FeedHostChanged)(nil),
	(*FeedModeratorAdded)(nil),
	(*FeedModeratorRemoved)(nil),
	(*FeedManagerSpeakerMode)(nil),
	(*FeedOpenLinkDeleted)(nil),
	(*FeedUnknown)(nil),
	(*FeedPayload)(nil),
	(*FeedEvent)(nil),
	(*Event)(nil),
	(*emptypb.Empty)(nil),
}
var file_arisa_proto_depIdxs = []int32{
	0,
	8,
	11,
	12,
	0,
	28,
	47,
	29,
	1,
	2,
	3,
	26,
	28,
	30,
	32,
	32,
	32,
	28,
	31,
	31,
	31,
	32,
	32,
	32,
	32,
	33,
	34,
	35,
	36,
	37,
	38,
	39,
	40,
	41,
	42,
	43,
	44,
	26,
	45,
	28,
	31,
	46,
	48,
	4,
	5,
	6,
	7,
	9,
	10,
	13,
	14,
	16,
	17,
	18,
	20,
	21,
	23,
	48,
	48,
	47,
	48,
	48,
	48,
	48,
	48,
	28,
	15,
	26,
	47,
	19,
	27,
	22,
	24,
	25,
	58,
	42,
	42,
	42,
	0,
}

func init() { file_arisa_proto_init() }
func file_arisa_proto_init() {
	if File_arisa_proto != nil {
		return
	}
	file_arisa_proto_msgTypes[1].OneofWrappers = []any{}
	file_arisa_proto_msgTypes[4].OneofWrappers = []any{}
	file_arisa_proto_msgTypes[6].OneofWrappers = []any{
		(*SendMediaByChunkRequest_Metadata)(nil),
		(*SendMediaByChunkRequest_FileMetadata)(nil),
		(*SendMediaByChunkRequest_Chunk)(nil),
	}
	file_arisa_proto_msgTypes[17].OneofWrappers = []any{}
	file_arisa_proto_msgTypes[19].OneofWrappers = []any{}
	file_arisa_proto_msgTypes[22].OneofWrappers = []any{}
	file_arisa_proto_msgTypes[24].OneofWrappers = []any{}
	file_arisa_proto_msgTypes[27].OneofWrappers = []any{}
	file_arisa_proto_msgTypes[32].OneofWrappers = []any{}
	file_arisa_proto_msgTypes[33].OneofWrappers = []any{}
	file_arisa_proto_msgTypes[41].OneofWrappers = []any{
		(*FeedPayload_UserJoined)(nil),
		(*FeedPayload_UserLeft)(nil),
		(*FeedPayload_UserKicked)(nil),
		(*FeedPayload_MessageDeleted)(nil),
		(*FeedPayload_MessageChanged)(nil),
		(*FeedPayload_MessageHidden)(nil),
		(*FeedPayload_HostChanged)(nil),
		(*FeedPayload_ModeratorAdded)(nil),
		(*FeedPayload_ModeratorRemoved)(nil),
		(*FeedPayload_ManagerSpeakerMode)(nil),
		(*FeedPayload_OpenLinkDeleted)(nil),
		(*FeedPayload_Unknown)(nil),
	}
	file_arisa_proto_msgTypes[42].OneofWrappers = []any{}
	file_arisa_proto_msgTypes[43].OneofWrappers = []any{
		(*Event_Message)(nil),
		(*Event_Feed)(nil),
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_arisa_proto_rawDesc), len(file_arisa_proto_rawDesc)),
			NumEnums:      4,
			NumMessages:   44,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_arisa_proto_goTypes,
		DependencyIndexes: file_arisa_proto_depIdxs,
		EnumInfos:         file_arisa_proto_enumTypes,
		MessageInfos:      file_arisa_proto_msgTypes,
	}.Build()
	File_arisa_proto = out.File
	file_arisa_proto_goTypes = nil
	file_arisa_proto_depIdxs = nil
}
