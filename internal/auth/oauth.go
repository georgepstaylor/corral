package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
	Error        string `json:"error"`
	ErrorDesc    string `json:"error_description"`
}

type pkceCodes struct {
	Verifier  string
	Challenge string
}

func generatePKCE() (pkceCodes, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return pkceCodes{}, err
	}
	verifier := base64.RawURLEncoding.EncodeToString(b)
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	return pkceCodes{Verifier: verifier, Challenge: challenge}, nil
}

func generateState() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func buildAuthURL(scopes []string, state, challenge string) string {
	scopeStr := strings.Join(scopesForAuthURL(scopes), " ")
	q := url.Values{}
	q.Set("response_type", "code")
	q.Set("client_id", oauthClientID)
	q.Set("redirect_uri", oauthCallback)
	q.Set("scope", scopeStr)
	q.Set("state", state)
	q.Set("code_challenge", challenge)
	q.Set("code_challenge_method", "S256")
	return authURL + "?" + q.Encode()
}

func postToken(body url.Values) (tokenResponse, int, error) {
	req, err := http.NewRequest(http.MethodPost, tokenURL, strings.NewReader(body.Encode()))
	if err != nil {
		return tokenResponse{}, 0, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := httpClient.Do(req)
	if err != nil {
		return tokenResponse{}, 0, fmt.Errorf("token request failed: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return tokenResponse{}, resp.StatusCode, err
	}

	var tr tokenResponse
	if err := json.Unmarshal(raw, &tr); err != nil {
		return tokenResponse{}, resp.StatusCode, fmt.Errorf("parse token response: %w", err)
	}
	if tr.Error != "" {
		msg := tr.Error
		if tr.ErrorDesc != "" {
			msg += ": " + tr.ErrorDesc
		}
		return tr, resp.StatusCode, fmt.Errorf("%s", msg)
	}
	if resp.StatusCode >= 400 {
		return tr, resp.StatusCode, fmt.Errorf("token endpoint returned %d", resp.StatusCode)
	}
	return tr, resp.StatusCode, nil
}

func exchangeAuthCode(code, verifier string) (Config, error) {
	body := url.Values{}
	body.Set("grant_type", "authorization_code")
	body.Set("code", code)
	body.Set("redirect_uri", oauthCallback)
	body.Set("client_id", oauthClientID)
	body.Set("code_verifier", verifier)

	tr, _, err := postToken(body)
	if err != nil {
		return Config{}, err
	}
	return configFromTokenResponse(tr), nil
}

func exchangeRefreshToken(refreshToken string) (Config, error) {
	body := url.Values{}
	body.Set("grant_type", "refresh_token")
	body.Set("refresh_token", refreshToken)
	body.Set("client_id", oauthClientID)

	tr, status, err := postToken(body)
	if err != nil {
		if status == 401 || status == 400 {
			return Config{}, fmt.Errorf("session expired — run `corral use --reauth` or `corral add` to log in again: %w", err)
		}
		return Config{}, err
	}
	cfg := configFromTokenResponse(tr)
	if cfg.RefreshToken == "" {
		cfg.RefreshToken = refreshToken
	}
	return cfg, nil
}

func configFromTokenResponse(tr tokenResponse) Config {
	cfg := Config{
		OAuthToken:     tr.AccessToken,
		RefreshToken:   tr.RefreshToken,
		ExpirationTime: expirationFromExpiresIn(tr.ExpiresIn),
	}
	if tr.Scope != "" {
		cfg.Scopes = strings.Fields(tr.Scope)
	}
	return cfg
}

func expirationFromExpiresIn(seconds int) string {
	if seconds <= 0 {
		seconds = 3600
	}
	return time.Now().UTC().Add(time.Duration(seconds) * time.Second).Format(time.RFC3339Nano)
}

// expiryBuffer treats a token as expired this long before its real expiry, so
// a request issued just under the wire still has a valid token by the time it
// reaches Cloudflare (clock skew + request latency). Mirrors Wrangler's behaviour.
const expiryBuffer = time.Minute

func isExpired(cfg Config) bool {
	if cfg.OAuthToken == "" {
		return true
	}
	if cfg.ExpirationTime == "" {
		return true
	}
	exp, err := time.Parse(time.RFC3339Nano, cfg.ExpirationTime)
	if err != nil {
		exp, err = time.Parse(time.RFC3339, cfg.ExpirationTime)
	}
	if err != nil {
		return true
	}
	return !time.Now().Add(expiryBuffer).Before(exp)
}
