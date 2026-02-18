package enzona

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/AlexGI2002/enzona-go/constants"
	httpclient "github.com/AlexGI2002/enzona-go/http"
)

type MerchantInfo struct {
	ConsumerKey    string
	ConsumerSecret string
	token          string
	expireAt       int64 // epoch milliseconds
	client         *http.Client
	mu             sync.Mutex
	SkipTLS        bool
}

// NewMerchantInfo creates a new MerchantInfo. If skipTLS is true, TLS verification is disabled.
func NewMerchantInfo(key, secret string, skipTLS bool) *MerchantInfo {
	return &MerchantInfo{
		ConsumerKey:    key,
		ConsumerSecret: secret,
		SkipTLS:        skipTLS,
		client:         httpclient.NewHTTPClient(skipTLS),
	}
}

func (m *MerchantInfo) httpClient() *http.Client {
	return m.client
}

// Authenticate requests a token from the token endpoint
func (m *MerchantInfo) Authenticate() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.authenticate()
}

func (m *MerchantInfo) authenticate() error {
	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	form.Set("scope", constants.Scope)

	req, err := http.NewRequest("POST", constants.APIHost()+constants.TokenPath, bytes.NewBufferString(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(m.ConsumerKey, m.ConsumerSecret)

	resp, err := m.httpClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("token request failed: %d %s", resp.StatusCode, string(b))
	}

	var data struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return err
	}
	if data.AccessToken == "" {
		return errors.New("empty access token")
	}
	m.token = data.AccessToken
	// Treat expires_in as seconds (standard OAuth2), converting to epoch milliseconds
	m.expireAt = time.Now().UnixMilli() + (data.ExpiresIn * 1000)
	return nil
}

func (m *MerchantInfo) ensureToken() error {
	m.mu.Lock()
	if m.token != "" && time.Now().UnixMilli() < m.expireAt-5000 {
		// still valid (5s buffer)
		m.mu.Unlock()
		return nil
	}
	// We still hold the lock here if we need to authenticate
	// However, authenticate() also expects the lock to be held if we use the wrapper,
	// so we'll call the internal authenticate() while holding the lock.
	err := m.authenticate()
	m.mu.Unlock()
	return err
}

func (m *MerchantInfo) GetToken() (string, error) {
	if err := m.ensureToken(); err != nil {
		return "", err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.token, nil
}
