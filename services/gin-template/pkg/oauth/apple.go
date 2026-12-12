package oauth

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

const ProviderApple = "apple"
const appleIssuer = "https://appleid.apple.com"

type AppleClient struct {
	clientID, clientSecret string
	client                 *http.Client
}

// APPLE_CLIENT_SECRET is the signed, expiring client JWT, never the .p8 key.
func NewAppleClient() *AppleClient {
	client := newHTTPClient()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &AppleClient{os.Getenv("APPLE_CLIENT_ID"), os.Getenv("APPLE_CLIENT_SECRET"), client}
}

func (*AppleClient) Name() string { return ProviderApple }

func (a *AppleClient) Exchange(ctx context.Context, cred Credentials) (*Identity, error) {
	if a.clientID == "" || a.clientSecret == "" {
		return nil, ErrNotConfigured
	}
	if cred.Code == "" {
		return nil, ErrDenied
	}
	form := url.Values{
		"client_id": {a.clientID}, "client_secret": {a.clientSecret},
		"grant_type": {"authorization_code"}, "code": {cred.Code},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, appleIssuer+"/auth/token", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, ErrUnavailable
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, ErrUnavailable
	}
	defer resp.Body.Close()
	var result struct {
		Token string `json:"id_token"`
		Error string `json:"error"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes)).Decode(&result) != nil {
		return nil, ErrUnavailable
	}
	if result.Error == "invalid_client" {
		return nil, ErrNotConfigured
	}
	if result.Error == "invalid_grant" {
		return nil, ErrDenied
	}
	if resp.StatusCode != http.StatusOK || result.Token == "" {
		return nil, ErrUnavailable
	}

	var jwks struct {
		Keys []struct{ Kid, Kty, Alg, N, E string }
	}
	if getJSON(ctx, a.client, appleIssuer+"/auth/keys", &jwks) != nil {
		return nil, ErrUnavailable
	}
	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(result.Token, claims, func(t *jwt.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)
		for _, k := range jwks.Keys {
			if kid == "" || k.Kid != kid || k.Kty != "RSA" || k.Alg != "RS256" {
				continue
			}
			n, e1 := base64.RawURLEncoding.DecodeString(k.N)
			e, e2 := base64.RawURLEncoding.DecodeString(k.E)
			if e1 != nil || e2 != nil || len(n) < 256 || len(e) > 4 {
				return nil, ErrDenied
			}
			return &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(new(big.Int).SetBytes(e).Int64())}, nil
		}
		return nil, ErrDenied
	}, jwt.WithValidMethods([]string{"RS256"}), jwt.WithIssuer(appleIssuer), jwt.WithAudience(a.clientID), jwt.WithExpirationRequired())
	if err != nil || !token.Valid || claims.Subject == "" {
		return nil, ErrDenied
	}
	return &Identity{Provider: ProviderApple, OpenID: claims.Subject}, nil
}
