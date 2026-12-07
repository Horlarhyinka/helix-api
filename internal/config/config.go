package config

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator"
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	App     AppConfig     `mapstructure:"app" validate:"required"`
	JWT     JWTConfig     `mapstructure:"jwt" validate:"required"`
	DB      DBConfig      `mapstructure:"database" validate:"required"`
	Trace   TraceConfig   `mapstructure:"traces"`
	Metrics MetricsConfig `mapstructure:"metrics"`
	Cache   CacheConfig   `mapstructure:"cache"`
	SMTP    SMTPConfig    `mapstructure:"smtp"`
}

type AppConfig struct {
	Port   int    `mapstructure:"port" validate:"required"`
	Secret string `mapstructure:"secret" validate:"required,min=6"`
}

type DBConfig struct {
	User     string `mapstructure:"user" validate:"required"`
	Password string `mapstructure:"password" validate:"required"`
	Port     int    `mapstructure:"port" validate:"required"`
	Mode     string `mapstructure:"mode" validate:"required,oneof=disable allow prefer require verify-ca verify-full"`
	Cert     string `mapstructure:"cert"`
	Host     string `mapstructure:"host" validate:"required"`
	Name     string `mapstructure:"name" validate:"required"`
}

func (c *DBConfig) GetDSN() string {
	return fmt.Sprintf("host=%s port=%v user=%s password=%s dbname=%s sslmode=disable", c.Host, c.Port, c.User, c.Password, c.Name)
}

type CacheConfig struct {
	Host          string `mapstructure:"host" validate:"required"`
	Password      string `mapstructure:"password" validate:"required"`
	User          string `mapstructure:"user" validate:"required"`
	DefaultTTLSec int64  `mapstructure:"default_ttl_sec"`
}

type JWTConfig struct {
	Secret   string `mapstructure:"secret" validate:"required,min=6"`
	TTLSec   int64  `mapstructure:"ttl_sec" validate:"required"`
	Issuer   string `mapstructure:"issuer"`
	Audience string `mapstructure:"audience"`
}

type TraceConfig struct {
	CollectorAddr string `mapstructure:"collector_addr"`
}

type MetricsConfig struct {
	Address string `mapstructure:"addr"`
}

type SMTPConfig struct {
	Host     string `mapstructure:"host" validate:"required"`
	Port     string `mapstructure:"port" validate:"required,oneof=25 465 587 2525"`
	User     string `mapstructure:"user" validate:"required"`
	Password string `mapstructure:"password" validate:"required"`
	From     string `mapstructure:"from" validate:"required"`
}

func validateSslMode(sl validator.StructLevel) {
	dbConf := sl.Current().Interface().(DBConfig)
	if (dbConf.Mode == "verify-full" || dbConf.Mode == "verify-ca") && dbConf.Cert == "" {
		sl.ReportError(dbConf, "db.mode", "db", "ssl_cert_required", "mode, cert")
	}
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		panic(err)
	}
	viper.SetConfigType("yaml")
	viper.SetConfigFile("configs/config.yaml")
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	if err := viper.ReadInConfig(); err != nil {
		panic(err)
	}

	// Set Defaults
	viper.SetDefault("cache.max_ttl_sec", 3600)
	viper.SetDefault("jwt.ttl_sec", 900)
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.mode", "disable")
	// --
	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		panic(err)
	}

	validate := validator.New()
	validate.RegisterStructValidation(validateSslMode, config.DB)
	return &config
}
