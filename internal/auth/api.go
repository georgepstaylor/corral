package auth

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
)

// Account is a Cloudflare account available to the current session.
type Account struct {
	Name string
	ID   string
}

type accountsPage struct {
	Success bool `json:"success"`
	Result  []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"result"`
	ResultInfo struct {
		Page       int `json:"page"`
		TotalPages int `json:"total_pages"`
	} `json:"result_info"`
	Errors []struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"errors"`
}

// ListAccountsForConfig lists Cloudflare accounts using the token in cfg
// directly, without reading or refreshing the on-disk session. Used right after
// Login, when the freshly obtained credentials live only in memory. An env API
// token still takes precedence (see bearerTokenForAPI).
func ListAccountsForConfig(cfg Config) ([]Account, error) {
	token, err := bearerTokenForAPI(cfg)
	if err != nil {
		return nil, err
	}
	return listAccountsWithToken(token)
}

// ListAccounts returns Cloudflare accounts for the current OAuth session (refreshing tokens if needed).
func ListAccounts() ([]Account, error) {
	cfg, err := RefreshIfNeeded()
	if err != nil {
		if apiTokenFromEnv() == "" {
			return nil, err
		}
		cfg = Config{}
	}

	token, err := bearerTokenForAPI(cfg)
	if err != nil {
		return nil, err
	}
	return listAccountsWithToken(token)
}

func listAccountsWithToken(token string) ([]Account, error) {
	var all []Account
	page := 1
	for {
		u, err := url.Parse(apiBaseURL + "/accounts")
		if err != nil {
			return nil, err
		}
		q := u.Query()
		q.Set("page", strconv.Itoa(page))
		q.Set("per_page", "50")
		u.RawQuery = q.Encode()

		req, err := http.NewRequest(http.MethodGet, u.String(), nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("accounts request failed: %w", err)
		}

		raw, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}

		if resp.StatusCode >= 400 {
			return nil, fmt.Errorf("accounts API returned %d: %s", resp.StatusCode, string(raw))
		}

		var payload accountsPage
		if err := json.Unmarshal(raw, &payload); err != nil {
			return nil, fmt.Errorf("parse accounts response: %w", err)
		}
		if !payload.Success {
			if len(payload.Errors) > 0 {
				return nil, fmt.Errorf("accounts API error: %s", payload.Errors[0].Message)
			}
			return nil, fmt.Errorf("accounts API request failed")
		}

		for _, a := range payload.Result {
			if a.ID != "" {
				all = append(all, Account{Name: a.Name, ID: a.ID})
			}
		}

		totalPages := payload.ResultInfo.TotalPages
		if totalPages == 0 {
			break
		}
		if page >= totalPages {
			break
		}
		page++
	}
	return all, nil
}
