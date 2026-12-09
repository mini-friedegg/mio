package arisa

import "context"

type callConfig struct {
	ctx       context.Context
	thread    int64
	hasThread bool
	messageID int64
	count     int
	limit     int
}

type sendConfig struct {
	ctx       context.Context
	thread    int64
	hasThread bool
	mode      MediaMode
	hasMode   bool
	target    func(context.Context, *Client, *Bot) (*Channel, error)
}

type CallOption interface {
	applyCall(*callConfig)
}

type SendOption interface {
	applySend(*sendConfig)
}

type contextOption struct {
	ctx context.Context
}

func (o contextOption) applyCall(c *callConfig) { c.ctx = o.ctx }

func (o contextOption) applySend(c *sendConfig) { c.ctx = o.ctx }

func (o contextOption) applyKakaoLinkSend(c *kakaoLinkSendConfig) { c.ctx = o.ctx }

type threadOption struct {
	id int64
}

func (o threadOption) applyCall(c *callConfig) { c.thread, c.hasThread = o.id, true }

func (o threadOption) applySend(c *sendConfig) { c.thread, c.hasThread = o.id, true }

type messageIDOption struct {
	id int64
}

func (o messageIDOption) applyCall(c *callConfig) { c.messageID = o.id }

type countOption struct {
	n int
}

func (o countOption) applyCall(c *callConfig) { c.count = o.n }

type limitOption struct {
	n int
}

func (o limitOption) applyCall(c *callConfig) { c.limit = o.n }

type targetOption struct {
	resolve func(context.Context, *Client, *Bot) (*Channel, error)
}

func (o targetOption) applySend(c *sendConfig) { c.target = o.resolve }

type mediaModeOption struct {
	mode MediaMode
}

func (o mediaModeOption) applySend(c *sendConfig) { c.mode, c.hasMode = o.mode, true }

func WithContext(ctx context.Context) contextOption {
	return contextOption{ctx: ctx}
}

func WithThread(threadID int64) threadOption {
	return threadOption{id: threadID}
}

func WithMessageID(messageID int64) messageIDOption {
	return messageIDOption{id: messageID}
}

func WithCount(n int) countOption {
	return countOption{n: n}
}

func WithLimit(n int) limitOption {
	return limitOption{n: n}
}

func WithMediaMode(mode MediaMode) mediaModeOption {
	return mediaModeOption{mode: mode}
}

func WithTarget[T Target](target T) SendOption {
	return targetOption{resolve: func(ctx context.Context, c *Client, b *Bot) (*Channel, error) {
		return resolveChannel(ctx, c, b, target)
	}}
}

func newCallConfig(opts []CallOption) callConfig {
	cfg := callConfig{}
	for _, opt := range opts {
		if opt != nil {
			opt.applyCall(&cfg)
		}
	}
	return cfg
}

func newSendConfig(opts []SendOption) sendConfig {
	cfg := sendConfig{}
	for _, opt := range opts {
		if opt != nil {
			opt.applySend(&cfg)
		}
	}
	return cfg
}

func (cfg *callConfig) context(fallback context.Context) context.Context {
	if cfg.ctx != nil {
		return cfg.ctx
	}
	return orBackground(fallback)
}

func (cfg *callConfig) threadID(fallback int64) int64 {
	if cfg.hasThread {
		return cfg.thread
	}
	return fallback
}

func (cfg *callConfig) chatCount(fallback int) int {
	if cfg.count > 0 {
		return cfg.count
	}
	return fallback
}

func (cfg *callConfig) chatLimit(fallback int) int {
	if cfg.limit > 0 {
		return cfg.limit
	}
	return fallback
}

func (cfg *sendConfig) context(fallback context.Context) context.Context {
	if cfg.ctx != nil {
		return cfg.ctx
	}
	return orBackground(fallback)
}

func (cfg *sendConfig) threadID(fallback int64) int64 {
	if cfg.hasThread {
		return cfg.thread
	}
	return fallback
}

func (cfg *sendConfig) channel(ctx context.Context, c *Client, b *Bot, fallback int64) (int64, error) {
	if cfg.target == nil {
		return fallback, nil
	}
	ch, err := cfg.target(ctx, c, b)
	if err != nil {
		return 0, err
	}
	if ch == nil {
		return 0, ErrChannelNotFound
	}
	return ch.ID, nil
}

func (cfg *sendConfig) modes() []MediaMode {
	if !cfg.hasMode {
		return nil
	}
	return []MediaMode{cfg.mode}
}
