package log

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	appconfig "github.com/juhao5208/blog/server/config"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

// NewLogger 创建logger
func NewLogger(config appconfig.LogConfig) (*zap.Logger, error) {
	if strings.TrimSpace(config.Dir) == "" || strings.TrimSpace(config.File) == "" {
		return nil, fmt.Errorf("dir or file is required")
	}
	appconfig.ApplyDefaultLogConfig(&config)

	// 解析日志级别
	var level zapcore.Level
	if err := level.UnmarshalText([]byte(config.Level)); err != nil {
		return nil, fmt.Errorf("invalid log level: %s, error: %w", config.Level, err)
	}

	if err := os.MkdirAll(config.Dir, 0o755); err != nil {
		return nil, fmt.Errorf("failed to create directory: %s, error: %w", config.Dir, err)
	}

	// 配置lumberjack文件切割
	logPath := filepath.Join(config.Dir, config.File)
	fileWriter := zapcore.AddSync(&lumberjack.Logger{
		Filename:   logPath,
		MaxSize:    config.Size,
		MaxBackups: config.Backups,
		Compress:   config.Compress,
	})

	syncers := []zapcore.WriteSyncer{fileWriter}
	if config.ToStdout {
		syncers = append(syncers, zapcore.AddSync(os.Stdout))
	}
	writeSyncer := zapcore.NewMultiWriteSyncer(syncers...)

	encoder := buildEncoder(config)
	core := zapcore.NewCore(encoder, writeSyncer, level)
	opts := []zap.Option{
		zap.ErrorOutput(zapcore.AddSync(os.Stderr)),
	}

	if config.Caller {
		opts = append(opts, zap.AddCaller())
	}

	return zap.New(core, opts...), nil
}

// buildEncoder 构建encoder
func buildEncoder(config appconfig.LogConfig) zapcore.Encoder {
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.TimeKey = "ts"
	encoderConfig.LevelKey = "level"
	encoderConfig.CallerKey = "caller"
	encoderConfig.MessageKey = "msg"
	encoderConfig.StacktraceKey = "stacktrace"
	encoderConfig.EncodeTime = func(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
		enc.AppendString(t.Format(config.TimeFormat))
	}

	if strings.EqualFold(config.Format, "text") {
		encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
		return zapcore.NewConsoleEncoder(encoderConfig)
	}

	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	return zapcore.NewJSONEncoder(encoderConfig)
}
