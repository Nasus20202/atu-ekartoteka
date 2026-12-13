// Package logging writes structured zap log lines: production JSON
// (ISO-8601 ts, logger name, caller, msg, error) and a readable console
// form in development.
package logging

import (
	"context"
	"io"
	"math"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// ContextKey is the binding that names the module a line comes from.
const ContextKey = "context"

// Level names the logger accepts.
const (
	LevelTrace = zapcore.Level(-2)
	// LevelFatal is not zapcore.FatalLevel: a zap fatal check exits the
	// process, while this level is only a label.
	LevelFatal    = zapcore.Level(3)
	levelSilent   = zapcore.Level(math.MaxInt8)
	traceLabel    = "trace"
	debugLabel    = "debug"
	infoLabel     = "info"
	warnLabel     = "warn"
	errorLabel    = "error"
	fatalLabel    = "fatal"
	silentName    = "silent"
	development   = "development"
	testEnv       = "test"
	enableTestLog = "ENABLE_TEST_LOGS"
	logLevelEnv   = "LOG_LEVEL"
	nodeEnv       = "APP_ENV"
)

var levelNames = map[string]zapcore.Level{
	traceLabel: LevelTrace, debugLabel: zapcore.DebugLevel, infoLabel: zapcore.InfoLevel,
	warnLabel: zapcore.WarnLevel, errorLabel: zapcore.ErrorLevel, fatalLabel: LevelFatal,
	silentName: levelSilent,
}

type shared struct {
	mu       sync.Mutex
	level    zap.AtomicLevel
	sink     *dynamicWriter
	extras   []zapcore.Core
	jsonCore zapcore.Core
}

var root = newShared(os.Getenv)

func newShared(get func(string) string) *shared {
	out := io.Writer(os.Stdout)
	// Test runs stay silent unless test logs are asked for.
	if (testing.Testing() || get(nodeEnv) == testEnv) && get(enableTestLog) != "true" {
		out = io.Discard
	}
	s := &shared{level: zap.NewAtomicLevelAt(levelFromEnv(get)), sink: &dynamicWriter{w: out}}
	encoder := zapcore.NewJSONEncoder(encoderConfig())
	if get(nodeEnv) == development {
		encoder = zapcore.NewConsoleEncoder(encoderConfig())
	}
	s.jsonCore = zapcore.NewCore(encoder, zapcore.Lock(s.sink), s.level)
	return s
}

func encoderConfig() zapcore.EncoderConfig {
	return zapcore.EncoderConfig{
		MessageKey:     "msg",
		LevelKey:       "level",
		TimeKey:        "ts",
		NameKey:        "logger",
		CallerKey:      "caller",
		EncodeLevel:    encodeLevel,
		EncodeTime:     encodeUTCMillis,
		EncodeCaller:   zapcore.ShortCallerEncoder,
		EncodeDuration: encodeDurationMillis,
	}
}

func encodeLevel(level zapcore.Level, enc zapcore.PrimitiveArrayEncoder) {
	enc.AppendString(levelLabel(level))
}

// encodeUTCMillis renders the timestamp in UTC with milliseconds, so log
// lines sort and correlate with trace timestamps.
func encodeUTCMillis(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
	enc.AppendString(t.UTC().Format("2006-01-02T15:04:05.000Z07:00"))
}

func levelFromEnv(get func(string) string) zapcore.Level {
	if level, ok := levelNames[strings.ToLower(get(logLevelEnv))]; ok {
		return level
	}
	if get(nodeEnv) == development {
		return zapcore.DebugLevel
	}
	return zapcore.InfoLevel
}

func levelLabel(level zapcore.Level) string {
	switch {
	case level >= LevelFatal:
		return fatalLabel
	case level >= zapcore.ErrorLevel:
		return errorLabel
	case level >= zapcore.WarnLevel:
		return warnLabel
	case level >= zapcore.InfoLevel:
		return infoLabel
	case level >= zapcore.DebugLevel:
		return debugLabel
	default:
		return traceLabel
	}
}

// Root is the logger without a module binding.
func Root() *zap.Logger {
	return zap.New(&rootCore{shared: root}, zap.AddCaller())
}

// New creates a logger named for its module ("cron.scheduler",
// "auth.providers", ...); the name is the logger field of every line.
func New(module string) *zap.Logger {
	return Root().Named(module)
}

// FromContext returns the logger bound to ctx, so a core that exports to
// OpenTelemetry (see AddCore) correlates the record with the trace in ctx.
// The JSON core drops the context field; plain zap calls stay context-free.
func FromContext(ctx context.Context, logger *zap.Logger) *zap.Logger {
	if ctx == nil || logger == nil {
		return logger
	}
	return logger.With(zap.Reflect(ContextKey, ctx))
}

// AddCore attaches an extra core (the OpenTelemetry bridge) that receives
// every record after redaction and error serialization. Loggers created
// earlier see it. The returned function detaches it again.
func AddCore(extra zapcore.Core) (restore func()) {
	root.mu.Lock()
	defer root.mu.Unlock()
	root.extras = append(root.extras, extra)
	return func() {
		root.mu.Lock()
		defer root.mu.Unlock()
		for index, core := range root.extras {
			if core == extra {
				root.extras = append(root.extras[:index], root.extras[index+1:]...)
				return
			}
		}
	}
}

// SetOutput redirects the JSON lines and returns a function that restores the
// previous writer. Tests use it to read what was logged.
func SetOutput(w io.Writer) (restore func()) {
	return root.sink.swap(w)
}

// SetLevel changes the minimum level and returns a function that restores it.
func SetLevel(level zapcore.Level) (restore func()) {
	previous := root.level.Level()
	root.level.SetLevel(level)
	return func() { root.level.SetLevel(previous) }
}
