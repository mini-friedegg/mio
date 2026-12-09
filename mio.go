package mio

import "github.com/mini-friedegg/mio/arisa"

const DefaultAddr = arisa.DefaultAddr

type (
	Client         = arisa.Client
	ClientOption   = arisa.ClientOption
	EventStream    = arisa.EventStream
	Bot            = arisa.Bot
	BotOption      = arisa.BotOption
	CommandOption  = arisa.CommandOption
	CommandInfo    = arisa.CommandInfo
	ChatContext    = arisa.ChatContext
	Chat           = arisa.ChatContext
	Handler        = arisa.Handler
	Middleware     = arisa.Middleware
	FeedHandler    = arisa.FeedHandler
	ChatFunc       = arisa.ChatFunc
	FeedFunc       = arisa.FeedFunc
	MiddlewareFunc = arisa.MiddlewareFunc
	AnyHandler     = arisa.AnyHandler
	DeleteFunc     = arisa.DeleteFunc
	JoinFunc       = arisa.JoinFunc
	LeaveFunc      = arisa.LeaveFunc
	KickFunc       = arisa.KickFunc
	InviteFunc     = arisa.InviteFunc
	RevisedFunc    = arisa.RevisedFunc
	MediaFile      = arisa.MediaFile
	MediaMode      = arisa.MediaMode
	MediaOption    = arisa.MediaOption
	Attachment     = arisa.Attachment
	RichText       = arisa.RichText
	Target         = arisa.Target
	MediaInput     = arisa.MediaInput
	JSONNumber     = arisa.JSONNumber
	User           = arisa.User
	Channel        = arisa.Channel
	MessageEvent   = arisa.MessageEvent
	FeedEvent      = arisa.FeedEvent
	Credential     = arisa.Credential
	Aot            = arisa.Aot
)

const (
	MediaSingle   = arisa.MediaSingle
	MediaMultiple = arisa.MediaMultiple
)

var (
	Create             = arisa.NewBot
	NewBot             = arisa.NewBot
	NewClient          = arisa.NewClient
	WithDialOptions    = arisa.WithDialOptions
	WithPrefix         = arisa.WithPrefix
	WithIgnoreMine     = arisa.WithIgnoreMine
	WithReconnectDelay = arisa.WithReconnectDelay
	WithHandlerTimeout = arisa.WithHandlerTimeout
	WithAliases        = arisa.WithAliases
	WithDescription    = arisa.WithDescription
	WithRooms          = arisa.WithRooms
	WithCooldown       = arisa.WithCooldown
	NewChatContext     = arisa.NewChatContext
	PrepareMedia       = arisa.PrepareMedia
	PrepareMediaBytes  = arisa.PrepareMediaBytes
	WithMediaName      = arisa.WithMediaName
	WithMediaMIME      = arisa.WithMediaMIME
)
