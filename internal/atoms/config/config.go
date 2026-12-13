package config

import (
	"bufio"
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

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
	subMu         sync.RWMutex
	fileHash      [sha256.Size]byte
}

// ServerConfig HTTP 服务器配置
type ServerConfig struct {
	// 是否启用
	Enable bool `yaml:"enable"`
	// Web enables the subscription editor on the API listener.
	Web  bool   `yaml:"web"`
	Host string `yaml:"host"`
	// 监听端口
	Port int `yaml:"port"`
	// API Key (启用服务时必填)
	APIKey string `yaml:"api_key"`
}

// AccountConfig B站账号配置
type AccountConfig struct {
	SESSDATA   string `yaml:"sessdata"`
	BiliJct    string `yaml:"bili_jct"`
	Buvid3     string `yaml:"buvid3"`
	Buvid4     string `yaml:"buvid4"`
	CookieFile string `yaml:"cookie_file"`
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
	// 推送类型: onebot, qqofficial, webhook
	Type       string           `yaml:"type"`
	OneBot     OneBotConfig     `yaml:"onebot"`
	QQOfficial QQOfficialConfig `yaml:"qqofficial"`
	Webhook    WebhookConfig    `yaml:"webhook"`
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
	URL string `yaml:"url"`
	// Secret 用于计算 HMAC-SHA256 签名，留空则不签名
	Secret  string            `yaml:"secret"`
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
	// 超时时间(毫秒)
	TimeoutMs int `yaml:"timeout_ms"`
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
	// DynamicSince prevents a newly enabled subscription from replaying the feed.
	DynamicSince time.Time `yaml:"-" json:"-"`
}

// PushTarget 推送目标
type PushTarget struct {
	// 目标类型: group, private
	Type string `yaml:"type"`
	// 目标 ID (群号或 QQ 号)
	ID int64 `yaml:"id,omitempty"`
	// QQ 官方机器人按 AppID 分配的群标识，与普通群号不同。
	GroupOpenID string `yaml:"group_openid,omitempty" json:"group_openid,omitempty"`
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

	cfg := &Config{fileHash: sha256.Sum256(data)}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	// 设置默认值
	setDefaults(cfg)

	// 从 Netscape Cookie 文件填充账号信息（如果提供）
	if err := loadAccountCookies(&cfg.Account); err != nil {
		return nil, err
	}

	// 校验配置
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// LoadWithoutValidation 加载配置文件但不校验（用于登录模式）
func LoadWithoutValidation(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	cfg := &Config{fileHash: sha256.Sum256(data)}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	// 设置默认值
	setDefaults(cfg)

	// 从 Netscape Cookie 文件填充账号信息（如果提供，但跳过错误）
	_ = loadAccountCookies(&cfg.Account)

	return cfg, nil
}

// Save 保存配置到文件
func Save(cfg *Config, path string) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("写入配置文件失败: %w", err)
	}

	return nil
}

// Validate 校验配置必填项
func (c *Config) Validate() error {
	var errs []string

	if c.Account.SESSDATA == "" || c.Account.BiliJct == "" || c.Account.Buvid3 == "" || c.Account.Buvid4 == "" {
		errs = append(errs, "请使用 -login 扫码登录，或填全 account.sessdata/bili_jct/buvid3/buvid4")
	}

	switch c.Push.Type {
	case "onebot":
		if c.Push.OneBot.HTTPEndpoint == "" {
			errs = append(errs, "push.onebot.http_endpoint 不能为空")
		}
	case "qqofficial":
		if err := c.Push.QQOfficial.Validate(); err != nil {
			errs = append(errs, err.Error())
		}
	case "webhook":
		if c.Push.Webhook.URL == "" {
			errs = append(errs, "push.webhook.url 不能为空")
		}
	default:
		errs = append(errs, "push.type 必须是 onebot、qqofficial 或 webhook")
	}

	for i, sub := range c.Subscriptions {
		if c.Push.Type == "qqofficial" {
			if err := c.Push.ValidateTargets(sub.Targets); err != nil {
				errs = append(errs, fmt.Sprintf("subscriptions[%d]: %v", i, err))
			}
		} else {
			for _, t := range sub.Targets {
				if t.GroupOpenID != "" {
					errs = append(errs, fmt.Sprintf("subscriptions[%d]: group_openid 需要将 push.type 设置为 qqofficial", i))
					break
				}
			}
		}
	}

	if c.Server.Enable && (c.Server.Port <= 0 || c.Server.Port > 65535) {
		errs = append(errs, "server.port 必须在 1 到 65535 之间")
	}
	if c.Server.Enable && strings.TrimSpace(c.Server.APIKey) == "" {
		errs = append(errs, "server.api_key 启用服务器时必须设置")
	}

	if len(errs) > 0 {
		return fmt.Errorf("配置校验失败: %s", strings.Join(errs, "; "))
	}

	return nil
}

// loadAccountCookies 从 Netscape Cookie 文件提取账号凭据，未显式配置的字段才会被填充
func loadAccountCookies(acc *AccountConfig) error {
	if acc.CookieFile == "" {
		return nil
	}

	cookies, err := parseNetscapeCookieFile(acc.CookieFile)
	if err != nil {
		return fmt.Errorf("读取 cookie_file 失败: %w", err)
	}

	var missing []string

	if acc.SESSDATA == "" {
		if v, ok := cookies["SESSDATA"]; ok && v != "" {
			acc.SESSDATA = v
		} else {
			missing = append(missing, "SESSDATA")
		}
	}

	if acc.BiliJct == "" {
		if v, ok := cookies["bili_jct"]; ok && v != "" {
			acc.BiliJct = v
		} else {
			missing = append(missing, "bili_jct")
		}
	}

	if acc.Buvid3 == "" {
		if v, ok := cookies["buvid3"]; ok && v != "" {
			acc.Buvid3 = v
		} else {
			missing = append(missing, "buvid3")
		}
	}

	if acc.Buvid4 == "" {
		if v, ok := cookies["buvid4"]; ok && v != "" {
			acc.Buvid4 = v
		} else {
			missing = append(missing, "buvid4")
		}
	}

	if len(missing) > 0 {
		return fmt.Errorf("cookie_file 缺少必需字段: %s", strings.Join(missing, ", "))
	}

	return nil
}

// parseNetscapeCookieFile 解析 Netscape Cookie 文件，返回 name->value 映射
func parseNetscapeCookieFile(path string) (map[string]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	cookies := make(map[string]string)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		// 支持 #HttpOnly_ 前缀的 Netscape 行（Cookie-Editor 导出格式）
		if strings.HasPrefix(line, "#HttpOnly_") {
			line = strings.TrimPrefix(line, "#")
		} else if strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.Split(line, "\t")
		if len(parts) < 7 {
			parts = strings.Fields(line)
		}
		if len(parts) < 7 {
			continue
		}

		name := strings.TrimSpace(parts[5])
		if name == "" {
			continue
		}

		value := strings.TrimSpace(strings.Join(parts[6:], "\t"))
		cookies[name] = value
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return cookies, nil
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
	if cfg.Storage.Type == "" {
		cfg.Storage.Type = "sqlite"
	}
	if cfg.Storage.SQLitePath == "" {
		cfg.Storage.SQLitePath = "data/bililive.db"
	}
	if cfg.Storage.Redis.TimeoutMs <= 0 {
		cfg.Storage.Redis.TimeoutMs = 5000
	}
}
