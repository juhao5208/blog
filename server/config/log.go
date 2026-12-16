package config

import "strings"

const (
	DefaultLogLevel      = "info"
	DefaultLogSize       = 100
	DefaultLogBackups    = 10
	DefaultLogFormat     = "json"
	DefaultLogTimeFormat = "2006-01-02 15:04:05"
)

// LogConfig 日志配置
type LogConfig struct {
	Dir        string `mapstructure:"dir" yaml:"dir"  validate:"required"`     // 日志目录
	File       string `mapstructure:"file" yaml:"file"  validate:"required"`   // 日志文件
	Level      string `mapstructure:"level" yaml:"level"`                      // 日志级别，默认Info
	Size       int    `mapstructure:"size" yaml:"size"`                        // 单个日志文件最大体积，默认100MB
	Backups    int    `mapstructure:"backups" yaml:"backups"`                  // 最大备份数量，默认10
	Compress   bool   `mapstructure:"compress" yaml:"compress"`                // 备份文件是否压缩，默认true
	Format     string `mapstructure:"format" yaml:"format"  oneof:"text|json"` // 日志记录格式，默认json
	Caller     bool   `mapstructure:"caller" yaml:"caller"`                    // 是否记录调用文件、行号
	TimeFormat string `mapstructure:"time_format" yaml:"time_format"`          // 时间格式
	ToStdout   bool   `mapstructure:"to_stdout" yaml:"to_stdout"`              // 是否打印到终端，默认关闭
}

// ApplyDefaultLogConfig 设置日志默认配值
func ApplyDefaultLogConfig(config *LogConfig) {
	if strings.TrimSpace(config.Level) == "" {
		config.Level = DefaultLogLevel
	}
	if config.Size == 0 {
		config.Size = DefaultLogSize
	}
	if config.Backups == 0 {
		config.Backups = DefaultLogBackups
	}
	if strings.TrimSpace(config.Format) == "" {
		config.Format = DefaultLogFormat
	}
	if strings.TrimSpace(config.TimeFormat) == "" {
		config.TimeFormat = DefaultLogTimeFormat
	}
}

func (l *LogConfig) GetLogDir() string {
	return l.Dir
}

func (l *LogConfig) GetLogFile() string {
	return l.File
}

func (l *LogConfig) GetLogLevel() string {
	return strings.ToUpper(l.Level)
}

func (l *LogConfig) GetLogSize() int {
	return l.Size
}

func (l *LogConfig) GetLogBackups() int {
	return l.Backups
}

func (l *LogConfig) GetLogCompress() bool {
	return l.Compress
}

func (l *LogConfig) GetLogFormat() string {
	return l.Format
}

func (l *LogConfig) GetLogCaller() bool {
	return l.Caller
}

func (l *LogConfig) GetLogTimeFormat() string {
	return l.TimeFormat
}

func (l *LogConfig) GetLogToStdout() bool {
	return l.ToStdout
}
