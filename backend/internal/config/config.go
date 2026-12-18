package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server ServerConfig              `yaml:"server"`
	MySQL  map[string]DatabaseConfig `yaml:"mysql"`
	Redis  map[string]RedisConfig    `yaml:"redis"`
	LDAP   LDAPConfig                `yaml:"ldap"`
}

type ServerConfig struct {
	Addr     string `yaml:"addr"`
	LogLevel string `yaml:"log_level"`
}

type DatabaseConfig struct {
	DBAddr string `yaml:"db_addr"`
	DBUser string `yaml:"db_user"`
	DBPass string `yaml:"db_pass"`
	DBName string `yaml:"db_name"`
	DBPort int    `yaml:"db_port"`
}
type RedisConfig struct {
	Addr     string `yaml:"addr"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}
type LDAPConfig struct {
	Enabled      bool   `yaml:"enabled"`
	Host         string `yaml:"host"`
	Port         int    `yaml:"port"`
	BindDN       string `yaml:"bind_dn"`
	BindPassword string `yaml:"bind_password"`
	BaseDN       string `yaml:"base_dn"`
	UserFilter   string `yaml:"user_filter"`
	NameAttr     string `yaml:"name_attr"`
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	c := Config{Server: ServerConfig{Addr: ":8080", LogLevel: "info"}}
	if err := yaml.Unmarshal(data, &c); err != nil {
		return Config{}, err
	}
	if c.Server.Addr == "" {
		c.Server.Addr = ":8080"
	}
	return c, nil
}
