package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Config 主配置结构
type Config struct {
	// B站账号配置
	Account AccountConfig `yaml:"account"`
	// 检测配置
	Check CheckConfig `yaml:"check"`
	// 推送配置
	Push PushConfig `yaml:"push"`
	// 图片配置
	Image ImageConfig `yaml:"image"`
	// 存储配置
	Storage StorageConfig `yaml:"storage"`
	// HTTP 服务器配置
	Server ServerConfig `yaml:"server"`
	// 订阅列表
	Subscriptions []Subscription `yaml:"subscriptions"`
}

// ServerConfig HTTP 服务器配置
type ServerConfig struct {
	// 是否启用
	Enable bool `yaml:"enable"`
	// 监听端口
	Port int `yaml:"port"`
	// API Key (用于认证，留空则不启用认证)
	APIKey string `yaml:"api_key"`
}

// AccountConfig B站账号配置
type AccountConfig struct {
	SESSDATA string `yaml:"sessdata"`
	BiliJct  string `yaml:"bili_jct"`
	Buvid3   string `yaml:"buvid3"`
}

// CheckConfig 检测配置
type CheckConfig struct {
	// 动态检测间隔(秒)
	DynamicInterval int `yaml:"dynamic_interval"`
	// 直播检测间隔(秒) - 通过 WebSocket 实时推送，此选项备用
	LiveInterval int `yaml:"live_interval"`
	// 超时时间(秒)
	Timeout int `yaml:"timeout"`
}

// PushConfig 推送配置
type PushConfig struct {
	// 推送类型: onebot, webhook
	Type string `yaml:"type"`
	// OneBot 配置
	OneBot OneBotConfig `yaml:"onebot"`
	// Webhook 配置
	Webhook WebhookConfig `yaml:"webhook"`
}

// OneBotConfig OneBot 协议配置
type OneBotConfig struct {
	// HTTP API 地址
	HTTPEndpoint string `yaml:"http_endpoint"`
	// WebSocket 地址 (可选)
	WSEndpoint string `yaml:"ws_endpoint"`
	// Access Token
	AccessToken string `yaml:"access_token"`
}

// WebhookConfig Webhook 配置
type WebhookConfig struct {
	URL     string            `yaml:"url"`
	Headers map[string]string `yaml:"headers"`
}

// ImageConfig 图片配置
type ImageConfig struct {
	// 图片宽度
	Width int `yaml:"width"`
	// 主题色 (HEX 格式)
	ThemeColor string `yaml:"theme_color"`
	// 字体路径
	FontPath string `yaml:"font_path"`
	// 是否启用词云
	EnableWordCloud bool `yaml:"enable_wordcloud"`
}

// StorageConfig 存储配置
type StorageConfig struct {
	// 存储类型: sqlite, redis
	Type string `yaml:"type"`
	// SQLite 数据库路径
	SQLitePath string `yaml:"sqlite_path"`
	// Redis 配置
	Redis RedisConfig `yaml:"redis"`
}

// RedisConfig Redis 配置
type RedisConfig struct {
	Addr     string `yaml:"addr"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

// Subscription 订阅配置
type Subscription struct {
	// 主播 UID
	UID int64 `yaml:"uid"`
	// 主播名称 (可选，用于显示)
	Name string `yaml:"name"`
	// 推送目标
	Targets []PushTarget `yaml:"targets"`
	// 功能开关
	Features FeatureConfig `yaml:"features"`
}

// PushTarget 推送目标
type PushTarget struct {
	// 目标类型: group, private
	Type string `yaml:"type"`
	// 目标 ID (群号或 QQ 号)
	ID int64 `yaml:"id"`
}

// FeatureConfig 功能开关
type FeatureConfig struct {
	// 直播开始通知
	LiveStart bool `yaml:"live_start"`
	// 直播结束通知
	LiveEnd bool `yaml:"live_end"`
	// 直播报告
	LiveReport bool `yaml:"live_report"`
	// 动态推送
	Dynamic bool `yaml:"dynamic"`
	// At 全体成员
	AtAll bool `yaml:"at_all"`
}

// Load 加载配置文件
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	// 设置默认值
	setDefaults(cfg)

	return cfg, nil
}

// setDefaults 设置默认值
func setDefaults(cfg *Config) {
	if cfg.Check.DynamicInterval <= 0 {
		cfg.Check.DynamicInterval = 30
	}
	if cfg.Check.LiveInterval <= 0 {
		cfg.Check.LiveInterval = 60
	}
	if cfg.Check.Timeout <= 0 {
		cfg.Check.Timeout = 10
	}
	if cfg.Image.Width <= 0 {
		cfg.Image.Width = 1000
	}
	if cfg.Image.ThemeColor == "" {
		cfg.Image.ThemeColor = "#d3edfa"
	}
	if cfg.Storage.Type == "" {
		cfg.Storage.Type = "sqlite"
	}
	if cfg.Storage.SQLitePath == "" {
		cfg.Storage.SQLitePath = "data/bililive.db"
	}
}
