package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/BurntSushi/toml"
)

type MainConfig struct {
	AppName string `toml:"appName"`
	Host    string `toml:"host"`
	Port    int    `toml:"port"`
}

type MysqlConfig struct {
	Host         string `toml:"host"`
	Port         int    `toml:"port"`
	User         string `toml:"user"`
	Password     string `toml:"password"`
	DatabaseName string `toml:"databaseName"`
}

type RedisConfig struct {
	Host     string `toml:"host"`
	Port     int    `toml:"port"`
	Password string `toml:"password"`
	Db       int    `toml:"db"`
}

type AuthCodeConfig struct {
	AccessKeyID     string `toml:"accessKeyID"`
	AccessKeySecret string `toml:"accessKeySecret"`
	SignName        string `toml:"signName"`
	TemplateCode    string `toml:"templateCode"`
}

type LogConfig struct {
	LogPath string `toml:"logPath"`
}

type KafkaConfig struct {
	MessageMode string        `toml:"messageMode"`
	HostPort    string        `toml:"hostPort"`
	LoginTopic  string        `toml:"loginTopic"`
	LogoutTopic string        `toml:"logoutTopic"`
	ChatTopic   string        `toml:"chatTopic"`
	Partition   int           `toml:"partition"`
	Timeout     time.Duration `toml:"timeout"`
}

type StaticSrcConfig struct {
	StaticAvatarPath string `toml:"staticAvatarPath"`
	StaticFilePath   string `toml:"staticFilePath"`
}

type Config struct {
	MainConfig      `toml:"mainConfig"`
	MysqlConfig     `toml:"mysqlConfig"`
	RedisConfig     `toml:"redisConfig"`
	AuthCodeConfig  `toml:"authCodeConfig"`
	LogConfig       `toml:"logConfig"`
	KafkaConfig     `toml:"kafkaConfig"`
	StaticSrcConfig `toml:"staticSrcConfig"`
}

var (
	cfg        *Config
	cfgLoadErr error
	cfgOnce    sync.Once
)

// LoadConfig reads configuration from config files.
//
// Loading order:
// 1. KAMA_CHAT_CONFIG (if set) - only this file will be loaded.
// 2. ./configs/config.toml
// 3. ./configs/config_local.toml (overrides previous values)
func LoadConfig() error {
	next := new(Config)

	if envPath := os.Getenv("KAMA_CHAT_CONFIG"); envPath != "" {
		if _, err := toml.DecodeFile(envPath, next); err != nil {
			return fmt.Errorf("decode config file %q: %w", envPath, err)
		}
		cfg = next
		return nil
	}

	loadedAny := false
	for _, path := range []string{"configs/config.toml", "configs/config_local.toml"} {
		exists, err := fileExists(path)
		if err != nil {
			return err
		}
		if !exists {
			continue
		}
		if _, err = toml.DecodeFile(path, next); err != nil {
			return fmt.Errorf("decode config file %q: %w", path, err)
		}
		loadedAny = true
	}
	if !loadedAny {
		return errors.New("no config file found: expected configs/config.toml or configs/config_local.toml")
	}

	cfg = next
	return nil
}

func GetConfig() *Config {
	cfgOnce.Do(func() {
		cfgLoadErr = LoadConfig()
	})
	if cfgLoadErr != nil {
		panic(cfgLoadErr)
	}
	return cfg
}

func fileExists(path string) (bool, error) {
	abs := filepath.Clean(path)
	info, err := os.Stat(abs)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, fmt.Errorf("stat config file %q: %w", path, err)
	}
	return !info.IsDir(), nil
}
