package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	App      AppConfig
	Cors     CorsConfig
}

type ServerConfig struct {
	Port         string
	ReadTimeout  int
	WriteTimeout int
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		d.User, d.Password, d.Host, d.Port, d.Name)
}

type JWTConfig struct {
	Secret      string
	ExpireHours int
	Issuer      string
}

type AppConfig struct {
	Name string
	Mode string
}

// CorsConfig 仅从环境变量 CORS_ORIGINS（逗号分隔）读取，避开 viper 对 []string 的 env 解码限制。
// mapstructure:"-" 表示不参与 viper 自动解码，由 Load 手动填充。
type CorsConfig struct {
	Origins []string `mapstructure:"-"`
}

var cfg *Config

func Load(path string) (*Config, error) {
	v := viper.New()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	setDefaults(v)

	if path != "" {
		if _, err := os.Stat(path); err == nil {
			v.SetConfigFile(path)
			if err := v.ReadInConfig(); err != nil {
				return nil, fmt.Errorf("read config: %w", err)
			}
		}
	}

	var c Config
	if err := v.Unmarshal(&c); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	c.Cors.Origins = []string{"*"}
	if envv := strings.TrimSpace(os.Getenv("CORS_ORIGINS")); envv != "" {
		var origins []string
		for _, o := range strings.Split(envv, ",") {
			if o = strings.TrimSpace(o); o != "" {
				origins = append(origins, o)
			}
		}
		if len(origins) > 0 {
			c.Cors.Origins = origins
		}
	}

	cfg = &c
	return cfg, nil
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("server.port", "8080")
	v.SetDefault("server.readTimeout", 60)
	v.SetDefault("server.writeTimeout", 60)

	v.SetDefault("database.host", "127.0.0.1")
	v.SetDefault("database.port", "3306")
	v.SetDefault("database.user", "root")
	v.SetDefault("database.password", "")
	v.SetDefault("database.name", "personal_site")

	v.SetDefault("jwt.secret", "change-me-in-production")
	v.SetDefault("jwt.expireHours", 72)
	v.SetDefault("jwt.issuer", "personal-site")

	v.SetDefault("app.name", "personal-site")
	v.SetDefault("app.mode", "debug")
}

func Get() *Config {
	return cfg
}
