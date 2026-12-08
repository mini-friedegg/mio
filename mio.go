package mio

import "github.com/mini-friedegg/mio/arisa"

const DefaultAddr = arisa.DefaultAddr

type (
	Client        = arisa.Client
	ClientOption  = arisa.ClientOption
	EventStream   = arisa.EventStream
	Bot           = arisa.Bot
	BotOption     = arisa.BotOption
	CommandOption = arisa.CommandOption
	CommandInfo   = arisa.CommandInfo
	ChatContext   = arisa.ChatContext
	Chat          = arisa.ChatContext
	Handler       = arisa.Handler
	Middleware    = arisa.Middleware
	FeedHandler   = arisa.FeedHandler
	MediaFile     = arisa.MediaFile
	MediaMode     = arisa.MediaMode
	MediaOption   = arisa.MediaOption
	Attachment    = arisa.Attachment
	MarkdownText  = arisa.MarkdownText
	User          = arisa.User
	Channel       = arisa.Channel
	MessageEvent  = arisa.MessageEvent
	FeedEvent     = arisa.FeedEvent
	Credential    = arisa.Credential
	Aot           = arisa.Aot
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
	WithSeenLimit      = arisa.WithSeenLimit
	WithLogger         = arisa.WithLogger
	WithClientOptions  = arisa.WithClientOptions
	WithAliases        = arisa.WithAliases
	WithDescription    = arisa.WithDescription
	WithRooms          = arisa.WithRooms
	WithCooldown       = arisa.WithCooldown
	NewChatContext     = arisa.NewChatContext
	PrepareMedia       = arisa.PrepareMedia
	PrepareMediaBytes  = arisa.PrepareMediaBytes
	WithMediaName      = arisa.WithMediaName
	WithMediaMIME      = arisa.WithMediaMIME
	WithAdbSerial      = arisa.WithAdbSerial
	WithAdbPath        = arisa.WithAdbPath
	ParseMarkdown      = arisa.ParseMarkdown
	FormatMarkdown     = arisa.FormatMarkdown
)
