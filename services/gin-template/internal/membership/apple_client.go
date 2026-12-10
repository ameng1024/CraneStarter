package membership

import (
	"context"
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"aurvis.cn/crane-starter/gin-template/pkg/config"
)

const (
	appleProdBaseURL    = "https://api.storekit.itunes.apple.com"
	appleSandboxBaseURL = "https://api.storekit-sandbox.itunes.apple.com"
	appleRootCAURL      = "https://www.apple.com/certificateauthority/AppleRootCA-G3.cer"
)

// appleTransaction App Store 交易信息（JWS 解码后的关键字段）
type appleTransaction struct {
	TransactionID         string `json:"transactionId"`
	OriginalTransactionID string `json:"originalTransactionId"`
	BundleID              string `json:"bundleId"`
	ProductID             string `json:"productId"`
	Type                  string `json:"type"`
	AppAccountToken       string `json:"appAccountToken"`
	PurchaseDate          int64  `json:"purchaseDate"`
	OriginalPurchaseDate  int64  `json:"originalPurchaseDate"`
	ExpiresDate           int64  `json:"expiresDate"`
	RevocationDate        int64  `json:"revocationDate"`
	RevocationReason      int    `json:"revocationReason"`
	InAppOwnershipType    string `json:"inAppOwnershipType"`
	Environment           string `json:"environment"`
	Price                 int64  `json:"price"`
	Currency              string `json:"currency"`
	SignedDate            int64  `json:"signedDate"`
	SubscriptionGroupID   string `json:"subscriptionGroupIdentifier"`
	OfferType             int    `json:"offerType"`
}

// appleNotificationPayload 苹果服务端通知 V2
type appleNotificationPayload struct {
	NotificationType string `json:"notificationType"`
	Subtype          string `json:"subtype"`
	NotificationUUID string `json:"notificationUUID"`
	Version          string `json:"version"`
	SignedDate       int64  `json:"signedDate"`
	Data             struct {
		AppAppleID            int64  `json:"appAppleId"`
		BundleID              string `json:"bundleId"`
		BundleVersion         string `json:"bundleVersion"`
		Environment           string `json:"environment"`
		SignedTransactionInfo string `json:"signedTransactionInfo"`
		SignedRenewalInfo     string `json:"signedRenewalInfo"`
		Status                int    `json:"status"`
	} `json:"data"`
}

// appleClient 负责 JWS 验签与 App Store Server API 调用。
type appleClient struct {
	bundleID   string
	issuerID   string
	keyID      string
	privateKey *ecdsa.PrivateKey
	env        string
	rootCAPath string

	httpClient *http.Client

	rootMu      sync.RWMutex
	rootPool    *x509.CertPool
	rootFetched time.Time
	rootSource  string
	rootErr     error
	rootErrAt   time.Time
}

func newAppleClient(cfg config.AppleConfig) (*appleClient, error) {
	if cfg.BundleID == "" || cfg.IssuerID == "" || cfg.KeyID == "" || cfg.PrivateKeyPath == "" {
		return nil, ErrAppleNotConfigured
	}
	keyBytes, err := os.ReadFile(cfg.PrivateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("读取 Apple 私钥失败: %w", err)
	}
	privateKey, err := parseECPrivateKey(keyBytes)
	if err != nil {
		return nil, fmt.Errorf("解析 Apple 私钥失败: %w", err)
	}

	env := strings.ToLower(strings.TrimSpace(cfg.Environment))
	if env != "sandbox" && env != "production" {
		env = "production"
	}

	return &appleClient{
		bundleID:   cfg.BundleID,
		issuerID:   cfg.IssuerID,
		keyID:      cfg.KeyID,
		privateKey: privateKey,
		env:        env,
		rootCAPath: cfg.RootCAPath,
		httpClient: &http.Client{Timeout: 15 * time.Second},
	}, nil
}

func parseECPrivateKey(keyBytes []byte) (*ecdsa.PrivateKey, error) {
	block, _ := pem.Decode(keyBytes)
	if block == nil {
		return nil, errors.New("私钥不是有效的 PEM 格式")
	}
	// .p8 通常是 PKCS#8
	if key, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		ec, ok := key.(*ecdsa.PrivateKey)
		if !ok {
			return nil, errors.New("私钥不是 EC 类型")
		}
		return ec, nil
	}
	if key, err := x509.ParseECPrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	return nil, errors.New("不支持的私钥格式")
}

// baseURL 返回当前环境的 App Store Server API 地址
func (c *appleClient) baseURL() string {
	if c.env == "sandbox" {
		return appleSandboxBaseURL
	}
	return appleProdBaseURL
}

// apiToken 生成 App Store Server API 鉴权 JWT（ES256）
func (c *appleClient) apiToken() (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"iss": c.issuerID,
		"iat": now.Unix(),
		"exp": now.Add(10 * time.Minute).Unix(),
		"aud": "appstoreconnect-v1",
		"bid": c.bundleID,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	token.Header["kid"] = c.keyID
	signed, err := token.SignedString(c.privateKey)
	if err != nil {
		return "", fmt.Errorf("生成 Apple API Token 失败: %w", err)
	}
	return signed, nil
}

// get 调用 App Store Server API
func (c *appleClient) get(ctx context.Context, path string) ([]byte, error) {
	token, err := c.apiToken()
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL()+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求 Apple 接口失败: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Apple 接口返回 %d: %s", resp.StatusCode, truncateRunes(string(body), 200))
	}
	return body, nil
}

// lookupTransaction 主动查询单笔交易（权威源，用于客户端收据校验与对账兜底）
func (c *appleClient) lookupTransaction(ctx context.Context, transactionID string) (*appleTransaction, error) {
	body, err := c.get(ctx, "/inApps/v1/transactions/"+transactionID)
	if err != nil {
		return nil, err
	}
	var result struct {
		SignedTransactionInfo string `json:"signedTransactionInfo"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析 Apple 交易响应失败: %w", err)
	}
	if result.SignedTransactionInfo == "" {
		return nil, errors.New("Apple 未返回交易信息")
	}
	payload, err := c.verifyJWS(result.SignedTransactionInfo)
	if err != nil {
		return nil, err
	}
	var tx appleTransaction
	if err := json.Unmarshal(payload, &tx); err != nil {
		return nil, fmt.Errorf("解析交易信息失败: %w", err)
	}
	return &tx, nil
}

// lookupSubscriptionTransactions 查询订阅组内最近交易，供对账使用
func (c *appleClient) lookupSubscriptionTransactions(ctx context.Context, transactionID string) ([]*appleTransaction, error) {
	body, err := c.get(ctx, "/inApps/v1/subscriptions/"+transactionID)
	if err != nil {
		return nil, err
	}
	var result struct {
		Data []struct {
			LastTransactions []struct {
				SignedTransactionInfo string `json:"signedTransactionInfo"`
			} `json:"lastTransactions"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析订阅状态失败: %w", err)
	}

	var out []*appleTransaction
	for _, group := range result.Data {
		for _, item := range group.LastTransactions {
			if item.SignedTransactionInfo == "" {
				continue
			}
			payload, err := c.verifyJWS(item.SignedTransactionInfo)
			if err != nil {
				continue
			}
			var tx appleTransaction
			if err := json.Unmarshal(payload, &tx); err != nil {
				continue
			}
			out = append(out, &tx)
		}
	}
	return out, nil
}

// verifyJWS 校验苹果 JWS 签名并返回 payload。
// 证书链必须能验证到可信根证书；根证书不可用时直接拒绝，绝不降级放行。
func (c *appleClient) verifyJWS(token string) ([]byte, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errors.New("JWS 格式不合法")
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, fmt.Errorf("解码 JWS header 失败: %w", err)
	}
	var header struct {
		Alg string   `json:"alg"`
		X5C []string `json:"x5c"`
	}
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return nil, fmt.Errorf("解析 JWS header 失败: %w", err)
	}
	if header.Alg != "ES256" {
		return nil, fmt.Errorf("不支持的签名算法: %s", header.Alg)
	}
	if len(header.X5C) == 0 {
		return nil, errors.New("JWS 缺少证书链")
	}

	certs := make([]*x509.Certificate, 0, len(header.X5C))
	for _, raw := range header.X5C {
		der, err := base64.StdEncoding.DecodeString(raw)
		if err != nil {
			return nil, fmt.Errorf("解码证书失败: %w", err)
		}
		cert, err := x509.ParseCertificate(der)
		if err != nil {
			return nil, fmt.Errorf("解析证书失败: %w", err)
		}
		certs = append(certs, cert)
	}
	leaf := certs[0]

	// 证书链验证：leaf → 中间证书 → 可信根
	pool, err := c.rootPoolCached(context.Background())
	if err != nil {
		return nil, err
	}
	intermediates := x509.NewCertPool()
	for _, cert := range certs[1:] {
		intermediates.AddCert(cert)
	}
	if _, err := leaf.Verify(x509.VerifyOptions{
		Roots:         pool,
		Intermediates: intermediates,
		KeyUsages:     []x509.ExtKeyUsage{x509.ExtKeyUsageAny},
	}); err != nil {
		return nil, fmt.Errorf("苹果证书链校验失败: %w", err)
	}

	// 用 leaf 公钥验证 JWS 签名
	parsed, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodECDSA); !ok {
			return nil, fmt.Errorf("签名方法不匹配: %v", t.Header["alg"])
		}
		return leaf.PublicKey, nil
	}, jwt.WithValidMethods([]string{"ES256"}))
	if err != nil || !parsed.Valid {
		return nil, fmt.Errorf("JWS 签名校验失败: %w", err)
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("解码 JWS payload 失败: %w", err)
	}
	return payload, nil
}

// rootPoolCached 获取 Apple 根证书池：配置文件 → 系统信任库 → 官方地址下载。
func (c *appleClient) rootPoolCached(ctx context.Context) (*x509.CertPool, error) {
	c.rootMu.RLock()
	if c.rootPool != nil && time.Since(c.rootFetched) < 24*time.Hour {
		pool := c.rootPool
		c.rootMu.RUnlock()
		return pool, nil
	}
	// 失败也缓存 5 分钟：否则每个伪造回调都会触发一次对外下载
	if c.rootErr != nil && time.Since(c.rootErrAt) < 5*time.Minute {
		err := c.rootErr
		c.rootMu.RUnlock()
		return nil, err
	}
	c.rootMu.RUnlock()

	c.rootMu.Lock()
	defer c.rootMu.Unlock()
	if c.rootPool != nil && time.Since(c.rootFetched) < 24*time.Hour {
		return c.rootPool, nil
	}
	if c.rootErr != nil && time.Since(c.rootErrAt) < 5*time.Minute {
		return nil, c.rootErr
	}

	if pool, err := c.loadRootPoolFromFile(); err == nil && pool != nil {
		c.rootPool = pool
		c.rootFetched = time.Now()
		c.rootSource = "file"
		return pool, nil
	}

	if pool, err := c.loadRootPoolFromSystem(); err == nil && pool != nil {
		c.rootPool = pool
		c.rootFetched = time.Now()
		c.rootSource = "system"
		return pool, nil
	}

	pool, err := c.downloadRootPool(ctx)
	if err != nil {
		wrapped := fmt.Errorf("无法获取 Apple 根证书，拒绝校验: %w", err)
		c.rootErr = wrapped
		c.rootErrAt = time.Now()
		return nil, wrapped
	}
	c.rootPool = pool
	c.rootFetched = time.Now()
	c.rootSource = "download"
	c.rootErr = nil
	return pool, nil
}

func (c *appleClient) loadRootPoolFromFile() (*x509.CertPool, error) {
	if strings.TrimSpace(c.rootCAPath) == "" {
		return nil, errors.New("未配置 root_ca_path")
	}
	raw, err := os.ReadFile(c.rootCAPath)
	if err != nil {
		return nil, err
	}
	pool := x509.NewCertPool()
	if pool.AppendCertsFromPEM(raw) {
		return pool, nil
	}
	// 兼容 DER 格式
	cert, err := x509.ParseCertificate(raw)
	if err != nil {
		return nil, err
	}
	pool.AddCert(cert)
	return pool, nil
}

func (c *appleClient) loadRootPoolFromSystem() (*x509.CertPool, error) {
	pool, err := x509.SystemCertPool()
	if err != nil || pool == nil {
		return nil, errors.New("系统信任库不可用")
	}
	return pool, nil
}

func (c *appleClient) downloadRootPool(ctx context.Context) (*x509.CertPool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, appleRootCAURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("下载根证书返回 %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	pool := x509.NewCertPool()
	if pool.AppendCertsFromPEM(raw) {
		return pool, nil
	}
	cert, err := x509.ParseCertificate(raw)
	if err != nil {
		return nil, err
	}
	pool.AddCert(cert)
	return pool, nil
}
