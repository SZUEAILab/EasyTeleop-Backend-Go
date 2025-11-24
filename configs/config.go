package configs

import (
	"strings"

	"github.com/spf13/viper"
)

// AppConfig 全局配置对象
var AppConfig Config

// Config 配置结构体，与yaml文件对应
type Config struct {
	Server ServerConfig `yaml:"server"`
	MySQL  MySQLConfig  `yaml:"mysql"`
	MQTT   MQTTConfig   `yaml:"mqtt"`
	JWT    JWTConfig    `yaml:"jwt"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port string `yaml:"port"`
	Mode string `yaml:"mode"`
}

// MySQLConfig MySQL数据库配置
type MySQLConfig struct {
	Host            string `yaml:"host"`
	Port            string `yaml:"port"`
	Username        string `yaml:"username"`
	Password        string `yaml:"password"`
	Database        string `yaml:"database"`
	MaxOpenConns    int    `yaml:"max_open_conns"`
	MaxIdleConns    int    `yaml:"max_idle_conns"`
	ConnMaxLifetime string `yaml:"conn_max_lifetime"`
}

// MQTTConfig MQTT配置
type MQTTConfig struct {
	Broker      string `yaml:"broker"`
	ClientID    string `yaml:"client_id"`
	Username    string `yaml:"username"`
	Password    string `yaml:"password"`
	KeepAlive   int    `yaml:"keep_alive"`
	DeviceTopic string `yaml:"device_topic"`
	QoS         int    `yaml:"qos"`
}

// JWTConfig JWT配置
type JWTConfig struct {
	Secret      string `yaml:"secret"`       // JWT签名密钥（生产环境需复杂密钥）
	ExpireHours int    `yaml:"expire_hours"` // 过期时间（小时）
}

// Load 加载配置文件（修正路径逻辑）
func Load(filename string) error {
	viper.AddConfigPath("./configs") // 配置文件在当前目录的 configs 子文件夹中

	viper.SetConfigType("yaml")
	if filename == "" {
		viper.SetConfigName("config") // 文件名：config.yaml
	} else {
		viper.SetConfigName(filename)
	}

	// 保留环境变量解析逻辑
	viper.AutomaticEnv()
	viper.SetEnvPrefix("EASYTELEOP")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// 读取配置文件（允许文件不存在，纯环境变量启动）
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return err
		}
	}

	return viper.Unmarshal(&AppConfig)
}
