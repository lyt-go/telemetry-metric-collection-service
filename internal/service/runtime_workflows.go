package service

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"metriccollector/internal/runtimeops"
)

func ProcessSampleBatch(items []string, failAt int, pool *runtimeops.HandlePool, audit *runtimeops.Audit, tx *runtimeops.Tx) (err error) {
	for i := range items {
		release, acquireErr := pool.Acquire()
		if acquireErr != nil {
			return tx.Finish(acquireErr)
		}
		func() {
			defer release()
			if i == failAt {
				err = runtimeops.ErrRejected
				return
			}
			tx.Stage(1)
		}()
		if err != nil {
			return tx.Finish(err)
		}
	}
	if err = tx.Finish(nil); err == nil {
		audit.Add("batch-complete")
	}
	return err
}

func PublishAggregation(tx *runtimeops.Tx, publisher *runtimeops.Publisher, audit *runtimeops.Audit, event string) error {
	tx.Stage(1)
	if err := tx.Finish(nil); err != nil {
		return err
	}
	for attempt := 0; attempt < 2; attempt++ {
		if err := publisher.Publish(event); err != nil {
			if errors.Is(err, runtimeops.ErrTemporary) {
				continue
			}
			return err
		}
		audit.Add("published:" + event)
		return nil
	}
	return runtimeops.ErrTemporary
}

func SubmitExport(adapter *runtimeops.Adapter, tx *runtimeops.Tx) error {
	for attempt := 0; attempt < 2; attempt++ {
		tx.Stage(1)
		err := runtimeops.Normalize(adapter.Send())
		if err == nil {
			return tx.Finish(nil)
		}
		if finishErr := tx.Finish(err); finishErr != nil {
			err = finishErr
		}
		var temp *runtimeops.TemporaryError
		if errors.As(err, &temp) || errors.Is(err, runtimeops.ErrTemporary) {
			continue
		}
		return err
	}
	return runtimeops.ErrTemporary
}

type BatchQueue struct {
	parser *runtimeops.BatchParser
	cache  *runtimeops.BatchCache
	gate   <-chan struct{}
	done   chan []string
}

func NewBatchQueue(parser *runtimeops.BatchParser, cache *runtimeops.BatchCache, gate <-chan struct{}) *BatchQueue {
	return &BatchQueue{parser: parser, cache: cache, gate: gate, done: make(chan []string, 4)}
}
func (q *BatchQueue) Submit(key string, values []string) []string {
	parsed := q.parser.Parse(values)
	q.cache.Put(key, parsed)
	exportCopy := append([]string(nil), parsed...)
	go func() { <-q.gate; q.done <- exportCopy }()
	return append([]string(nil), parsed...)
}
func (q *BatchQueue) Exported() <-chan []string  { return q.done }
func (q *BatchQueue) Cached(key string) []string { return q.cache.Get(key) }

func BuildRuleBundle(cache *runtimeops.BundleCache, key string, labels map[string]string, panicKey string) (bundle *runtimeops.Bundle, err error) {
	defer func() {
		if rec := recover(); rec != nil {
			bundle = nil
			err = fmt.Errorf("bundle build failed: %v", rec)
		}
	}()
	local := &runtimeops.Bundle{Name: key, Labels: make(map[string]string)}
	for k, v := range labels {
		if k == panicKey {
			panic("invalid label")
		}
		local.Labels[k] = v
	}
	local.Ready = true
	cache.Put(key, local)
	return local, nil
}

func ApplyDefaultLabels(input map[string]string, defaults map[string]string, validator runtimeops.Validator) (map[string]string, error) {
	out := runtimeops.NewLabels(input)
	for k, v := range defaults {
		if out[k] == "" {
			out[k] = v
		}
	}
	if validator != nil {
		if err := validator.Validate(out); err != nil {
			return nil, err
		}
	}
	return out, nil
}

type AsyncAudit struct {
	mu      sync.Mutex
	entries []string
}

func (a *AsyncAudit) Add(v string) { a.mu.Lock(); a.entries = append(a.entries, v); a.mu.Unlock() }
func (a *AsyncAudit) Entries() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]string(nil), a.entries...)
}
func RecordRequest(pool *runtimeops.RequestPool, audit *AsyncAudit, identity string, values []string, gate <-chan struct{}, done chan<- struct{}) {
	state := pool.Acquire(identity, values)
	snapshotIdentity := state.Identity
	snapshotValues := append([]string(nil), state.Values...)
	pool.Release(state)
	go func() { <-gate; audit.Add(snapshotIdentity + ":" + fmt.Sprint(snapshotValues)); done <- struct{}{} }()
}

func RunCollection(ctx context.Context, dispatcher *runtimeops.Dispatcher, attempt func(context.Context) error) <-chan error {
	// 透传调用方的 ctx（含请求超时与关闭信号），而不是丢弃成 context.Background()，
	// 否则超时/关闭后重试循环拿到的上下文永不取消，无法及时停掉。
	return dispatcher.Start(ctx, attempt)
}

func CollectSamples(ctx context.Context, inputs []string, work func(string) (string, error)) ([]string, error) {
	return runtimeops.Fanout(ctx, inputs, work)
}

type EffectCounter struct {
	mu    sync.Mutex
	seen  map[string]bool
	count int
}

func NewEffectCounter() *EffectCounter { return &EffectCounter{seen: make(map[string]bool)} }
func (e *EffectCounter) Apply(key string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.seen[key] {
		e.seen[key] = true
		e.count++
	}
}
func (e *EffectCounter) Count() int { e.mu.Lock(); defer e.mu.Unlock(); return e.count }

func RetryJob(store *runtimeops.JobStore, effects *EffectCounter, id string, stale <-chan struct{}) {
	key := "export:" + id
	store.Save(runtimeops.Job{ID: id, State: "running", IdempotencyKey: key, Version: 1})
	go func() { <-stale; store.Save(runtimeops.Job{ID: id, State: "running", IdempotencyKey: key, Version: 1}) }()
	effects.Apply(key)
	store.Save(runtimeops.Job{ID: id, State: "succeeded", IdempotencyKey: key, Version: 2})
}

func WaitForDispatcher(ctx context.Context, d *runtimeops.Dispatcher) error {
	done := make(chan struct{})
	go func() { d.Wait(); close(done) }()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SleepAttempt 返回一个带延迟的尝试函数。与裸 time.Sleep 不同，
// 延迟可被 ctx 取消打断，超时或关闭时无需等满整个 delay 即可返回。
func SleepAttempt(delay time.Duration, err error) func(context.Context) error {
	return func(ctx context.Context) error {
		if delay <= 0 {
			return err
		}
		t := time.NewTimer(delay)
		defer t.Stop()
		select {
		case <-t.C:
			return err
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}
