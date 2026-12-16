package config

type DBConfig struct {
	Driver          string `mapstructure:"driver" yaml:"driver" validate:"required"`
	Host            string `mapstructure:"host" yaml:"host" validate:"required"`
	Port            string `mapstructure:"port" yaml:"port" validate:"required"`
	User            string `mapstructure:"user" yaml:"user" validate:"required"`
	Password        string `mapstructure:"password" yaml:"password" validate:"required"`
	Database        string `mapstructure:"database" yaml:"database" validate:"required"`
	MaxOpenConns    int    `mapstructure:"max_open_conns" yaml:"max_open_conns"`
	MaxIdleConns    int    `mapstructure:"max_idle_conns" yaml:"max_idle_conns"`
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime" yaml:"conn_max_lifetime"`
	SSLMode         bool   `mapstructure:"ssl_mode" yaml:"ssl_mode"`
}

func (d *DBConfig) GetDbDriver() string {
	return d.Driver
}

func (d *DBConfig) GetDbHost() string {
	return d.Host
}

func (d *DBConfig) GetDbPort() string {
	return d.Port
}

func (d *DBConfig) GetDbUser() string {
	return d.User
}

func (d *DBConfig) GetDbPwd() string {
	return d.Password
}

func (d *DBConfig) GetDbName() string {
	return d.Database
}

func (d *DBConfig) GetMaxOpenConns() int {
	return d.MaxOpenConns
}

func (d *DBConfig) GetMaxIdleConns() int {
	return d.MaxIdleConns
}

func (d *DBConfig) GetConnMaxLifetime() int {
	return d.ConnMaxLifetime
}

func (d *DBConfig) GetSSLMode() bool {
	return d.SSLMode
}
