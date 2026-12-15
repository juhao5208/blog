package config

type ServerConfig struct {
	Host       string `mapstructure:"host" yaml:"host" validate:"required"`
	Port       int    `mapstructure:"port" yaml:"port" validate:"required"`
	Mode       string `mapstructure:"mode" yaml:"mode" validate:"required,oneof=dev staging prod"`
	TlsEnabled bool   `mapstructure:"tls_enabled" yaml:"tls_enabled"`
	CertFile   string `mapstructure:"cert_file" yaml:"cert_file" validate:"required_if=TlsEnabled true"`
	KeyFile    string `mapstructure:"key_file" yaml:"key_file" validate:"required_if=TlsEnabled true"`
}
