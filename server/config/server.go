package config

type ServerConfig struct {
	Host       string `mapstructure:"host" yaml:"host" validate:"required"`
	Port       int    `mapstructure:"port" yaml:"port" validate:"required"`
	Mode       string `mapstructure:"mode" yaml:"mode" validate:"required,oneof=dev staging prod"`
	TlsEnabled bool   `mapstructure:"tls_enabled" yaml:"tls_enabled"`
	CertFile   string `mapstructure:"cert_file" yaml:"cert_file" validate:"required_if=TlsEnabled true"`
	KeyFile    string `mapstructure:"key_file" yaml:"key_file" validate:"required_if=TlsEnabled true"`
}

func (s *ServerConfig) GetServerHost() string {
	return s.Host
}

func (s *ServerConfig) GetServerPort() int {
	return s.Port
}

func (s *ServerConfig) GetServerMode() string {
	return s.Mode
}

func (s *ServerConfig) GetServerTlsEnabled() bool {
	return s.TlsEnabled
}

func (s *ServerConfig) GetServerCertFile() string {
	return s.CertFile
}

func (s *ServerConfig) GetServerKeyFile() string {
	return s.KeyFile
}
