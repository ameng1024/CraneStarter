package config

import (
	"strings"

	"github.com/spf13/viper"
)

// Config 配置结构
type Config struct {
	SeedDemo bool           `mapstructure:"seed_demo"`
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	Pprof    PprofConfig    `mapstructure:"pprof"`
	Sentry   SentryConfig   `mapstructure:"sentry"`
	Tracing  TracingConfig  `mapstructure:"tracing"`
	OSS      OSSConfig      `mapstructure:"oss"`
	COS      COSConfig      `mapstructure:"cos"`
	Mail     MailConfig     `mapstructure:"mail"`
	SMS      SMSConfig      `mapstructure:"sms"`
	Payment  PaymentConfig  `mapstructure:"payment"`
	Apple    AppleConfig    `mapstructure:"apple"`
	OAuth    OAuthConfig    `mapstructure:"oauth"`
}

// HuaweiOAuthConfig 对应华为开发者中心为该应用颁发的 OAuth 客户端凭据。
type HuaweiOAuthConfig struct {
	ClientID     string `mapstructure:"client_id"`
	ClientSecret string `mapstructure:"client_secret"`
}

// OAuthConfig 第三方登录配置。留空表示该渠道未启用。
type OAuthConfig struct {
	Huawei HuaweiOAuthConfig `mapstructure:"huawei"`
	WeChat WeChatOAuthConfig `mapstructure:"wechat"`
	QQ     QQOAuthConfig     `mapstructure:"qq"`
}

// WeChatOAuthConfig 微信登录。服务端拿客户端带回的授权码换取 openid。
type WeChatOAuthConfig struct {
	AppID     string `mapstructure:"app_id"`
	AppSecret string `mapstructure:"app_secret"`
}

// QQOAuthConfig QQ 登录。移动端 SDK 直接把 access_token 和 openid 交给客户端，
// 服务端只拿 AppID 校验这个 token 是不是发给本应用的，不需要 AppSecret。
type QQOAuthConfig struct {
	AppID string `mapstructure:"app_id"`
}

// PaymentConfig 会员支付渠道配置。留空表示该渠道未启用。
type PaymentConfig struct {
	Wechat WechatPayConfig `mapstructure:"wechat"`
	Alipay AlipayPayConfig `mapstructure:"alipay"`
}

// WechatPayConfig 微信支付 V3 配置（Native 扫码 / APP 下单共用商户参数）
type WechatPayConfig struct {
	AppID          string `mapstructure:"app_id"`
	MchID          string `mapstructure:"mch_id"`
	SerialNo       string `mapstructure:"serial_no"`
	APIv3Key       string `mapstructure:"api_v3_key"`
	PrivateKeyPath string `mapstructure:"private_key_path"`
	NotifyURL      string `mapstructure:"notify_url"`
	// PublicKeyID / PublicKey 用于「微信支付公钥」模式的回调验签（商户平台未使用平台证书时）。
	// 两个都填才启用，留空则回落到下载平台证书。
	PublicKeyID string `mapstructure:"public_key_id"`
	PublicKey   string `mapstructure:"public_key"`
}

// AlipayPayConfig 支付宝配置
type AlipayPayConfig struct {
	AppID      string `mapstructure:"app_id"`
	PrivateKey string `mapstructure:"private_key"`
	PublicKey  string `mapstructure:"public_key"`
	NotifyURL  string `mapstructure:"notify_url"`
	ReturnURL  string `mapstructure:"return_url"`
	IsProd     bool   `mapstructure:"is_prod"`
}

// AppleConfig App Store Server API / 服务端通知配置
type AppleConfig struct {
	BundleID       string `mapstructure:"bundle_id"`
	IssuerID       string `mapstructure:"issuer_id"`
	KeyID          string `mapstructure:"key_id"`
	PrivateKeyPath string `mapstructure:"private_key_path"` // App Store Connect 下载的 .p8
	Environment    string `mapstructure:"environment"`      // sandbox / production
	// RootCAPath 指定 Apple Root CA G3 证书路径（PEM 或 DER）。
	// 留空时按「系统信任库 → 官方地址下载」顺序获取；都失败则拒绝校验，绝不降级放行。
	RootCAPath string `mapstructure:"root_ca_path"`
	// RevokeOnRefund 苹果退款 / 撤销后是否立即收回权益
	RevokeOnRefund bool `mapstructure:"revoke_on_refund"`
	// ReconcileEnabled 是否开启每日交易对账兜底
	ReconcileEnabled bool `mapstructure:"reconcile_enabled"`
}

// SMSConfig 短信通道配置。
// 腾讯云负责验证码短信（登录 / 注册 / 重置密码 / 绑定手机号共用同一个模板，
// 模板变量 {1} 为 6 位验证码）；阿里云负责可选的站内信提醒（无变量静态模板）。
type SMSConfig struct {
	// 阿里云：站内信短信提醒
	Region          string `mapstructure:"region"`
	AccessKeyID     string `mapstructure:"access_key_id"`
	AccessKeySecret string `mapstructure:"access_key_secret"`
	SignName        string `mapstructure:"sign_name"`
	TemplateCode    string `mapstructure:"template_code"`

	// 腾讯云：验证码短信
	Tencent TencentSMSConfig `mapstructure:"tencent"`
}

// TencentSMSConfig 腾讯云短信配置。
// 五个字段都填齐才会真正发短信；缺任意一项视为未配置。
type TencentSMSConfig struct {
	SecretID   string `mapstructure:"secret_id"`
	SecretKey  string `mapstructure:"secret_key"`
	SdkAppID   string `mapstructure:"sdk_app_id"`
	SignName   string `mapstructure:"sign_name"`
	TemplateID string `mapstructure:"template_id"`
	// Region 短信接口地域，默认 ap-guangzhou
	Region string `mapstructure:"region"`
}

// MailConfig 邮件发送配置（SMTP）。
// Host 为空表示未配置：开发环境走日志回显，生产环境接口直接返回“邮件服务未配置”。
type MailConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	From     string `mapstructure:"from"`
	FromName string `mapstructure:"from_name"`
}

// COSConfig 腾讯云对象存储配置
type COSConfig struct {
	SecretID  string `mapstructure:"secret_id"`
	SecretKey string `mapstructure:"secret_key"`
	Bucket    string `mapstructure:"bucket"`
	Region    string `mapstructure:"region"`
	BaseURL   string `mapstructure:"base_url"`
	Prefix    string `mapstructure:"prefix"`
}

// OSSConfig 对象存储配置
type OSSConfig struct {
	Endpoint        string `mapstructure:"endpoint"`
	AccessKeyID     string `mapstructure:"access_key_id"`
	AccessKeySecret string `mapstructure:"access_key_secret"`
	BucketName      string `mapstructure:"bucket_name"`
	Region          string `mapstructure:"region"`
	RoleARN         string `mapstructure:"role_arn"`
	RoleSession     string `mapstructure:"role_session"`
	CDNURL          string `mapstructure:"cdn_url"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port         int    `mapstructure:"port"`
	Mode         string `mapstructure:"mode"`
	ReadTimeout  int    `mapstructure:"read_timeout"`
	WriteTimeout int    `mapstructure:"write_timeout"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Driver          string `mapstructure:"driver"`
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	Database        string `mapstructure:"database"`
	Username        string `mapstructure:"username"`
	Password        string `mapstructure:"password"`
	MaxOpenConns    int    `mapstructure:"max_open_conns"`
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"`
}

// RedisConfig Redis 配置
type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

// JWTConfig JWT 配置
type JWTConfig struct {
	Secret string `mapstructure:"secret"`
	Expire int    `mapstructure:"expire"`
}

// PprofConfig Pprof 性能分析配置
type PprofConfig struct {
	Enabled bool `mapstructure:"enabled"`
}

// SentryConfig Sentry 错误追踪配置
type SentryConfig struct {
	Enabled          bool    `mapstructure:"enabled"`
	DSN              string  `mapstructure:"dsn"`
	Environment      string  `mapstructure:"environment"`
	TracesSampleRate float64 `mapstructure:"traces_sample_rate"`
	Debug            bool    `mapstructure:"debug"`
}

// TracingConfig OpenTelemetry 配置
type TracingConfig struct {
	Enabled        bool   `mapstructure:"enabled"`
	ServiceName    string `mapstructure:"service_name"`
	JaegerEndpoint string `mapstructure:"jaeger_endpoint"`
}

// Load 加载配置
func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./config")
	viper.AddConfigPath(".")

	// 支持环境变量覆盖：database.host -> DATABASE_HOST
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	// 尝试读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	return decode()
}

// LoadWithFile 从指定文件加载配置
func LoadWithFile(configFile string) (*Config, error) {
	viper.SetConfigFile(configFile)
	viper.SetConfigType("yaml")

	// 支持环境变量覆盖：database.host -> DATABASE_HOST
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	return decode()
}

func decode() (*Config, error) {
	viper.SetDefault("seed_demo", false)
	// Register optional SMS keys so Viper also reads environment-only settings.
	viper.SetDefault("sms.region", "cn-hangzhou")
	for _, key := range []string{"access_key_id", "access_key_secret", "sign_name", "template_code"} {
		viper.SetDefault("sms."+key, "")
	}
	for _, key := range []string{
		"sms.tencent.secret_id", "sms.tencent.secret_key", "sms.tencent.sdk_app_id",
		"sms.tencent.sign_name", "sms.tencent.template_id",
	} {
		viper.SetDefault(key, "")
	}
	viper.SetDefault("sms.tencent.region", "ap-guangzhou")

	// 会员支付与苹果内购：容器里只通过环境变量注入，必须先声明默认键，
	// 否则 viper.Unmarshal 拿不到这些 key（AutomaticEnv 只影响 Get，不影响 Unmarshal）。
	for _, key := range []string{
		"payment.wechat.app_id", "payment.wechat.mch_id", "payment.wechat.serial_no",
		"payment.wechat.api_v3_key", "payment.wechat.private_key_path", "payment.wechat.notify_url",
		"payment.wechat.public_key_id", "payment.wechat.public_key",
		"payment.alipay.app_id", "payment.alipay.private_key", "payment.alipay.public_key",
		"payment.alipay.notify_url", "payment.alipay.return_url",
		"apple.bundle_id", "apple.issuer_id", "apple.key_id", "apple.private_key_path",
		"apple.environment", "apple.root_ca_path",
	} {
		viper.SetDefault(key, "")
	}
	viper.SetDefault("payment.alipay.is_prod", false)
	viper.SetDefault("apple.revoke_on_refund", true)
	viper.SetDefault("apple.reconcile_enabled", true)
	// 第三方登录凭据同理，可能只通过环境变量注入
	for _, key := range []string{
		"oauth.wechat.app_id", "oauth.wechat.app_secret", "oauth.qq.app_id", "oauth.huawei.client_id", "oauth.huawei.client_secret",
	} {
		viper.SetDefault(key, "")
	}
	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	return &config, nil
}
