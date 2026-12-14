package logging

import (
	"context"
	"errors"
	"io"
	"sync"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func encodeDurationMillis(d time.Duration, enc zapcore.PrimitiveArrayEncoder) {
	enc.AppendInt64(d.Milliseconds())
}

// dynamicWriter is the JSON core's sink: SetOutput swaps its target without
// rebuilding the core, so loggers created earlier follow the redirect.
type dynamicWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (d *dynamicWriter) Write(p []byte) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.w.Write(p)
}

func (d *dynamicWriter) Sync() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if syncer, ok := d.w.(interface{ Sync() error }); ok {
		return syncer.Sync()
	}
	return nil
}

func (d *dynamicWriter) swap(w io.Writer) (restore func()) {
	d.mu.Lock()
	previous := d.w
	d.w = w
	d.mu.Unlock()
	return func() {
		d.mu.Lock()
		d.w = previous
		d.mu.Unlock()
	}
}

// rootCore is the tee over the JSON core and every attached extra core. Bound
// fields are stored filtered; extras are consulted per record, so AddCore
// after a logger was created still reaches it.
type rootCore struct {
	shared *shared
	bound  []zapcore.Field
	ctx    context.Context
}

// Enabled follows LOG_LEVEL for every sink: extra cores (the OpenTelemetry
// bridge) must not receive levels the configured level filters out.
func (c *rootCore) Enabled(level zapcore.Level) bool {
	return c.shared.level.Enabled(level)
}

func (c *rootCore) With(fields []zapcore.Field) zapcore.Core {
	clean, ctx := splitContext(fields)
	next := *c
	next.bound = append(append([]zapcore.Field{}, c.bound...), filterFields(clean, 0)...)
	if ctx != nil {
		next.ctx = ctx
	}
	return &next
}

func (c *rootCore) Check(ent zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if c.Enabled(ent.Level) {
		return ce.AddCore(ent, c)
	}
	return ce
}

func (c *rootCore) Write(ent zapcore.Entry, fields []zapcore.Field) error {
	clean, ctx := splitContext(fields)
	clean = filterFields(clean, 0)
	if ctx == nil {
		ctx = c.ctx
	}

	if !c.shared.level.Enabled(ent.Level) {
		return nil
	}

	var err error
	enriched := append(append([]zapcore.Field{}, clean...), contextFields(ctx)...)
	err = errors.Join(err, c.shared.jsonCore.With(c.bound).Write(ent, enriched))
	for _, extra := range c.shared.extraCores() {
		if !extra.Enabled(ent.Level) {
			continue
		}
		target := extra
		if len(c.bound) > 0 {
			target = target.With(c.bound)
		}
		extraFields := clean
		if ctx != nil {
			extraFields = append(append([]zapcore.Field{}, clean...), zap.Reflect(ContextKey, ctx))
		}
		err = errors.Join(err, target.Write(ent, extraFields))
	}
	return err
}

func (c *rootCore) Sync() error {
	err := c.shared.jsonCore.Sync()
	for _, extra := range c.shared.extraCores() {
		err = errors.Join(err, extra.Sync())
	}
	return err
}

func (s *shared) extraCores() []zapcore.Core {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]zapcore.Core{}, s.extras...)
}

var _ zapcore.Core = (*rootCore)(nil)
