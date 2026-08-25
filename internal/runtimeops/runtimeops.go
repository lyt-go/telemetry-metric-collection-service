package runtimeops

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var (
	ErrRejected  = errors.New("sample rejected")
	ErrTemporary = errors.New("temporary exporter failure")
)

type HandlePool struct {
	mu    sync.Mutex
	open  int
	peak  int
	limit int
}

func NewHandlePool(limit int) *HandlePool { return &HandlePool{limit: limit} }

func (p *HandlePool) Acquire() (func(), error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.open >= p.limit {
		return nil, errors.New("collector handle limit reached")
	}
	p.open++
	if p.open > p.peak {
		p.peak = p.open
	}
	var once sync.Once
	return func() { once.Do(func() { p.mu.Lock(); p.open--; p.mu.Unlock() }) }, nil
}

func (p *HandlePool) Peak() int { p.mu.Lock(); defer p.mu.Unlock(); return p.peak }
func (p *HandlePool) Open() int { p.mu.Lock(); defer p.mu.Unlock(); return p.open }

type Tx struct {
	mu        sync.Mutex
	commits   int
	rollbacks int
	partial   int
	committed int
}

func (t *Tx) Stage(n int) { t.mu.Lock(); t.partial += n; t.mu.Unlock() }
func (t *Tx) Commit() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.committed += t.partial
	t.partial = 0
	t.commits++
	return nil
}
func (t *Tx) Rollback() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.partial = 0
	t.rollbacks++
	return nil
}
func (t *Tx) Finish(opErr error) error {
	if opErr != nil {
		if rbErr := t.Rollback(); rbErr != nil {
			return errors.Join(opErr, rbErr)
		}
		return opErr
	}
	return t.Commit()
}
func (t *Tx) Counts() (int, int, int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.commits, t.rollbacks, t.committed
}

type Audit struct {
	mu     sync.Mutex
	events []string
}

func (a *Audit) Add(v string) { a.mu.Lock(); a.events = append(a.events, v); a.mu.Unlock() }
func (a *Audit) Events() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]string(nil), a.events...)
}

type Publisher struct {
	mu       sync.Mutex
	failures int
	calls    int
	events   []string
}

func NewPublisher(failures int) *Publisher { return &Publisher{failures: failures} }
func (p *Publisher) Publish(event string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls++
	if p.failures > 0 {
		p.failures--
		return ErrTemporary
	}
	p.events = append(p.events, event)
	return nil
}
func (p *Publisher) Snapshot() (int, []string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.calls, append([]string(nil), p.events...)
}

type RejectedError struct{ Message string }

func (e *RejectedError) Error() string { return e.Message }

type TemporaryError struct{ Message string }

func (e *TemporaryError) Error() string { return e.Message }
func (e *TemporaryError) Unwrap() error { return ErrTemporary }

type Adapter struct {
	mu      sync.Mutex
	results []error
	calls   int
}

func NewAdapter(results ...error) *Adapter {
	return &Adapter{results: append([]error(nil), results...)}
}
func (a *Adapter) Send() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.calls++
	if len(a.results) == 0 {
		return nil
	}
	err := a.results[0]
	a.results = a.results[1:]
	return err
}
func (a *Adapter) Calls() int   { a.mu.Lock(); defer a.mu.Unlock(); return a.calls }
func Normalize(err error) error { return err }

type BatchParser struct {
	mu  sync.Mutex
	buf []string
}

func (p *BatchParser) Parse(values []string) []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.buf = append(p.buf[:0], values...)
	return append([]string(nil), p.buf...)
}

type BatchCache struct {
	mu   sync.Mutex
	data map[string][]string
}

func NewBatchCache() *BatchCache { return &BatchCache{data: make(map[string][]string)} }
func (c *BatchCache) Put(key string, values []string) {
	c.mu.Lock()
	c.data[key] = append([]string(nil), values...)
	c.mu.Unlock()
}
func (c *BatchCache) Get(key string) []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.data[key]...)
}

type Bundle struct {
	Name   string
	Labels map[string]string
	Ready  bool
}
type BundleCache struct {
	mu   sync.Mutex
	data map[string]*Bundle
}

func NewBundleCache() *BundleCache { return &BundleCache{data: make(map[string]*Bundle)} }
func (c *BundleCache) Put(key string, b *Bundle) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cp := *b
	cp.Labels = cloneMap(b.Labels)
	c.data[key] = &cp
}
func (c *BundleCache) Get(key string) (*Bundle, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	b, ok := c.data[key]
	if !ok {
		return nil, false
	}
	cp := *b
	cp.Labels = cloneMap(b.Labels)
	return &cp, true
}
func cloneMap(src map[string]string) map[string]string {
	out := make(map[string]string, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

type Validator interface{ Validate(map[string]string) error }
type RequiredValidator struct{ Key string }

func (v *RequiredValidator) Validate(m map[string]string) error {
	if v == nil {
		return nil
	}
	if m[v.Key] == "" {
		return fmt.Errorf("missing label %s", v.Key)
	}
	return nil
}
func NewValidator(key string) Validator {
	if key == "" {
		return nil
	}
	return &RequiredValidator{Key: key}
}
func NewLabels(src map[string]string) map[string]string { return cloneMap(src) }

type RequestState struct {
	Identity string
	Values   []string
}
type RequestPool struct{ pool sync.Pool }

func NewRequestPool() *RequestPool {
	p := &RequestPool{}
	p.pool.New = func() any { return &RequestState{} }
	return p
}
func (p *RequestPool) Acquire(identity string, values []string) *RequestState {
	s := p.pool.Get().(*RequestState)
	s.Identity = identity
	s.Values = append(s.Values[:0], values...)
	return s
}
func (p *RequestPool) Release(s *RequestState) {
	s.Identity = ""
	s.Values = s.Values[:0]
	p.pool.Put(s)
}

type Dispatcher struct {
	mu    sync.Mutex
	wg    sync.WaitGroup
	calls int
}

func (d *Dispatcher) Run(ctx context.Context, attempt func() error) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		d.mu.Lock()
		d.calls++
		d.mu.Unlock()
		if err := attempt(); err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
	}
}
func (d *Dispatcher) Start(ctx context.Context, attempt func() error) <-chan error {
	ch := make(chan error, 1)
	d.wg.Add(1)
	go func() { defer d.wg.Done(); ch <- d.Run(ctx, attempt); close(ch) }()
	return ch
}
func (d *Dispatcher) Calls() int { d.mu.Lock(); defer d.mu.Unlock(); return d.calls }
func (d *Dispatcher) Wait()      { d.wg.Wait() }

func Fanout(ctx context.Context, inputs []string, work func(string) (string, error)) ([]string, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	type result struct {
		value string
		err   error
	}
	results := make(chan result, len(inputs))
	var wg sync.WaitGroup
	for _, input := range inputs {
		input := input
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, err := work(input)
			select {
			case results <- result{v, err}:
			case <-ctx.Done():
			}
		}()
	}
	go func() { wg.Wait(); close(results) }()
	out := make([]string, 0, len(inputs))
	for r := range results {
		if r.err != nil {
			cancel()
			return nil, r.err
		}
		out = append(out, r.value)
	}
	return out, nil
}

type Job struct {
	ID, State, IdempotencyKey string
	Version                   int
}
type JobStore struct {
	mu       sync.Mutex
	detail   map[string]Job
	list     map[string]Job
	rejected int
}

func NewJobStore() *JobStore {
	return &JobStore{detail: make(map[string]Job), list: make(map[string]Job)}
}

// Save 以乐观版本号 + 终态保护写入任务，返回是否被接受：
//   - 已 succeeded 的任务拒绝任何非 succeeded 的回写（成功状态不能倒退）；
//   - 旧版本不能覆盖新版本（挡住前一轮晚到的回调）。
func (s *JobStore) Save(job Job) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.detail[job.ID]
	if ok {
		if existing.State == "succeeded" && job.State != "succeeded" {
			s.rejected++
			return false
		}
		if job.Version < existing.Version {
			s.rejected++
			return false
		}
	}
	s.detail[job.ID], s.list[job.ID] = job, job
	return true
}
func (s *JobStore) Get(id string) (Job, Job) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.detail[id], s.list[id]
}
func (s *JobStore) Rejected() int { s.mu.Lock(); defer s.mu.Unlock(); return s.rejected }
