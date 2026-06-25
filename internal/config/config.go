package config

import (
	"fmt"
	"strings"
	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Log      LogConfig      `mapstructure:"log"`
	Redis    RedisConfig    `mapstructure:"redis"`
}

type ServerConfig struct {
	Port string `mapstructure:"port"`
	Mode string `mapstructure:"mode"`
}

type DatabaseConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Name     string `mapstructure:"name"`
}

type LogConfig struct {
	Level string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"` // 沒密碼就留空
	DB       int    `mapstructure:"db"`       // 用第幾號庫，默認 0
}

// Load 讀取配置文件，並返回 Config 結構體。
func Load() (*Config, error) {

	v := viper.New()

	// 默認值
	v.SetDefault("server.port", "8080")
	v.SetDefault("server.mode", "debug")

	// 設置配置文件名和路徑
	v.SetConfigName("config") // 配置文件名 (不帶擴展名)
	v.SetConfigType("yaml")   // 配置文件類型
	v.AddConfigPath(".")      // 當前目錄
	v.AddConfigPath("./config") // config 目錄


	

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// 配置文件未找到，使用默認值
			fmt.Println("配置文件未找到，使用默認值")
		}
	}

	v.SetEnvPrefix("")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	var config Config
	if err := v.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("無法解析配置文件: %w", err)
	}

	// 將模式轉換為小寫，避免大小寫問題
	config.Server.Mode = strings.ToLower(config.Server.Mode)

	return &config, nil

}