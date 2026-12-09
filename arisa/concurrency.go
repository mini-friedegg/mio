package arisa

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"
)

const (
	defaultMaxConcurrent = 64
	defaultDrainTimeout  = 5 * time.Second
	defaultMaxRoomQueue  = 256

	roomQueueShrinkAt    = 64
	roomQueueShrinkRatio = 4
)

func WithMaxConcurrent(n int) BotOption {
	return func(b *Bot) error {
		b.maxConcurrent = n
		return nil
	}
}

func WithPerRoomOrder(enabled bool) BotOption {
	return func(b *Bot) error {
		b.perRoomOrder = enabled
		return nil
	}
}

func WithDrainTimeout(d time.Duration) BotOption {
	return func(b *Bot) error {
		b.drainTimeout = d
		return nil
	}
}

func WithMaxRoomQueue(n int) BotOption {
	return func(b *Bot) error {
		if n <= 0 {
			b.maxRoomQueue = defaultMaxRoomQueue
			return nil
		}
		b.maxRoomQueue = n
		return nil
	}
}

type roomQueue struct {
	pending []func()
	notFull chan struct{}
	running bool
}

func (q *roomQueue) push(run func()) {
	q.pending = append(q.pending, run)
}

func (q *roomQueue) take() func() {
	task := q.pending[0]
	q.pending[0] = nil
	q.pending = q.pending[1:]
	if cap(q.pending) > roomQueueShrinkAt && len(q.pending)*roomQueueShrinkRatio <= cap(q.pending) {
		q.pending = slices.Clone(q.pending)
	}
	return task
}

func (q *roomQueue) fullSignal() chan struct{} {
	if q.notFull == nil {
		q.notFull = make(chan struct{})
	}
	return q.notFull
}

func (q *roomQueue) wake() {
	if q.notFull != nil {
		close(q.notFull)
		q.notFull = nil
	}
}

type tracker struct {
	mu    sync.Mutex
	count int
	idle  chan struct{}
}

func (t *tracker) add() {
	t.mu.Lock()
	if t.count == 0 {
		t.idle = make(chan struct{})
	}
	t.count++
	t.mu.Unlock()
}

func (t *tracker) done() {
	t.mu.Lock()
	if t.count > 0 {
		t.count--
		if t.count == 0 && t.idle != nil {
			close(t.idle)
			t.idle = nil
		}
	}
	t.mu.Unlock()
}

func (t *tracker) pending() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.count
}

func (t *tracker) wait(ctx context.Context) int {
	t.mu.Lock()
	n, idle := t.count, t.idle
	t.mu.Unlock()
	if n == 0 {
		return 0
	}
	if idle == nil {
		return n
	}
	if ctx == nil {
		<-idle
		return 0
	}
	select {
	case <-idle:
		return 0
	case <-ctx.Done():
	}
	return t.pending()
}

func (b *Bot) submitMessage(parent context.Context, m *MessageEvent) {
	if b == nil || m == nil {
		return
	}
	b.submit(parent, channelIDOf(m.Channel), func() { b.dispatchMessage(parent, m) })
}

func (b *Bot) submitFeed(parent context.Context, feed *FeedEvent) {
	if b == nil || feed == nil {
		return
	}
	b.submit(parent, channelIDOf(feed.Channel), func() { b.dispatchFeed(parent, feed) })
}

func (b *Bot) submit(ctx context.Context, channelID int64, run func()) {
	if b == nil || run == nil {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if !b.perRoomOrder || channelID == 0 {
		b.submitNow(ctx, run)
		return
	}
	b.submitOrdered(ctx, channelID, run)
}

func (b *Bot) submitNow(ctx context.Context, run func()) {
	if !b.begin() {
		return
	}
	if !b.acquire(ctx) {
		b.inflight.done()
		return
	}
	go func() {
		defer b.inflight.done()
		defer b.release()
		run()
	}()
}

func (b *Bot) submitOrdered(ctx context.Context, channelID int64, run func()) {
	limit := b.roomQueueLimit()
	for {
		b.roomsMu.Lock()
		if b.stopped() {
			b.roomsMu.Unlock()
			return
		}
		q := b.roomOf(channelID)
		if len(q.pending) < limit {
			q.push(func() {
				if !b.acquire(ctx) {
					return
				}
				defer b.release()
				run()
			})
			spawn := !q.running
			q.running = true
			b.roomsMu.Unlock()
			if !spawn {
				return
			}
			if !b.begin() {
				b.retireRoom(channelID, q)
				return
			}
			go b.runRoom(channelID, q)
			return
		}
		full := q.fullSignal()
		b.roomsMu.Unlock()
		select {
		case <-full:
		case <-b.closed:
			return
		case <-ctx.Done():
			return
		}
	}
}

func (b *Bot) roomOf(channelID int64) *roomQueue {
	q := b.rooms[channelID]
	if q == nil {
		if b.rooms == nil {
			b.rooms = make(map[int64]*roomQueue)
		}
		q = &roomQueue{}
		b.rooms[channelID] = q
	}
	return q
}

func (b *Bot) roomQueueLimit() int {
	if b.maxRoomQueue > 0 {
		return b.maxRoomQueue
	}
	return defaultMaxRoomQueue
}

func (b *Bot) runRoom(channelID int64, q *roomQueue) {
	defer b.inflight.done()
	for {
		b.roomsMu.Lock()
		if len(q.pending) == 0 {
			q.running = false
			if b.rooms[channelID] == q {
				delete(b.rooms, channelID)
			}
			q.wake()
			b.roomsMu.Unlock()
			return
		}
		task := q.take()
		q.wake()
		b.roomsMu.Unlock()
		task()
	}
}

func (b *Bot) retireRoom(channelID int64, q *roomQueue) {
	b.roomsMu.Lock()
	q.pending = nil
	q.running = false
	if b.rooms[channelID] == q {
		delete(b.rooms, channelID)
	}
	q.wake()
	b.roomsMu.Unlock()
}

func (b *Bot) wakeRooms() {
	b.roomsMu.Lock()
	for _, q := range b.rooms {
		q.wake()
	}
	b.roomsMu.Unlock()
}

func (b *Bot) begin() bool {
	b.inflight.add()
	if b.stopped() {
		b.inflight.done()
		return false
	}
	return true
}

func (b *Bot) acquire(ctx context.Context) bool {
	if ctx != nil && ctx.Err() != nil {
		return false
	}
	sem := b.sem
	if sem == nil {
		return !b.stopped()
	}
	select {
	case sem <- struct{}{}:
		return true
	default:
	}
	select {
	case sem <- struct{}{}:
		return true
	case <-b.closed:
		return false
	case <-ctx.Done():
		return false
	}
}

func (b *Bot) release() {
	if b.sem != nil {
		<-b.sem
	}
}

func (b *Bot) Close() error {
	return b.CloseContext(nil)
}

func (b *Bot) CloseContext(ctx context.Context) error {
	if b == nil {
		return nil
	}
	b.closeOnce.Do(func() {
		if b.closed != nil {
			close(b.closed)
		}
	})
	b.wakeRooms()
	b.closeStream()

	if ctx == nil {
		var cancel context.CancelFunc
		ctx, cancel = drainContext(b.drainTimeout)
		defer cancel()
	}
	remaining := b.drain(ctx)
	closeErr := b.client.Close()
	if remaining == 0 {
		return closeErr
	}
	drainErr := ctx.Err()
	if drainErr == nil {
		drainErr = context.DeadlineExceeded
	}
	if closeErr != nil {
		return errors.Join(drainErr, closeErr)
	}
	return drainErr
}

func (b *Bot) Wait() {
	if b == nil {
		return
	}
	b.drain(nil)
}

func (b *Bot) drain(ctx context.Context) int {
	if b == nil || b.inflight.pending() == 0 {
		return 0
	}
	n := b.inflight.wait(ctx)
	if n > 0 {
		b.logf("[go-arisa] shutdown: %d handler goroutine(s) still running", n)
	}
	return n
}

func (b *Bot) waitHandlers() {
	if b == nil {
		return
	}
	ctx, cancel := drainContext(b.drainTimeout)
	defer cancel()
	b.drain(ctx)
}

func drainContext(timeout time.Duration) (context.Context, context.CancelFunc) {
	if timeout <= 0 {
		return context.WithCancel(context.Background())
	}
	return context.WithTimeout(context.Background(), timeout)
}
