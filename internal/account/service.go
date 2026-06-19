package account

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"vibeEmbyPlayer/internal/config"
	"vibeEmbyPlayer/internal/emby"
	"vibeEmbyPlayer/internal/security"
)

const accountsFile = "accounts.json"

type SourceType string

const (
	SourceTypeEmby   SourceType = "Emby"
	SourceTypeWebDav SourceType = "WebDav"
	SourceTypeSMB    SourceType = "SMB"
)

type Service struct {
	mu          sync.Mutex
	config      *config.Service
	credentials *security.CredentialService
	emby        *emby.Client
	store       accountStore
}

type accountStore struct {
	Version  int       `json:"version"`
	Accounts []Account `json:"accounts"`
}

type Account struct {
	ID                string                        `json:"id"`
	Type              SourceType                    `json:"type"`
	Endpoint          string                        `json:"endpoint"`
	DisplayName       string                        `json:"displayName"`
	Username          string                        `json:"username"`
	UserID            string                        `json:"userId,omitempty"`
	ServerName        string                        `json:"serverName,omitempty"`
	AccessToken       string                        `json:"accessToken,omitempty"`
	EncryptedPassword *security.EncryptedCredential `json:"encryptedPassword,omitempty"`
	RememberPassword  bool                          `json:"rememberPassword"`
	AutoLogin         bool                          `json:"autoLogin"`
	Proxy             ProxyConfig                   `json:"proxy"`
	LastLoginAt       string                        `json:"lastLoginAt,omitempty"`
	LastUsedAt        string                        `json:"lastUsedAt,omitempty"`
}

type ProxyConfig struct {
	Enabled bool   `json:"enabled"`
	URL     string `json:"url"`
}

type PublicAccount struct {
	ID               string      `json:"id"`
	Type             SourceType  `json:"type"`
	Endpoint         string      `json:"endpoint"`
	DisplayName      string      `json:"displayName"`
	Username         string      `json:"username"`
	UserID           string      `json:"userId,omitempty"`
	ServerName       string      `json:"serverName,omitempty"`
	RememberPassword bool        `json:"rememberPassword"`
	AutoLogin        bool        `json:"autoLogin"`
	Proxy            ProxyConfig `json:"proxy"`
	LastLoginAt      string      `json:"lastLoginAt,omitempty"`
	LastUsedAt       string      `json:"lastUsedAt,omitempty"`
	CanAutoLogin     bool        `json:"canAutoLogin"`
}

type LoginRequest struct {
	Type             SourceType  `json:"type"`
	Endpoint         string      `json:"endpoint"`
	Username         string      `json:"username"`
	Password         string      `json:"password"`
	DisplayName      string      `json:"displayName"`
	RememberPassword bool        `json:"rememberPassword"`
	AutoLogin        bool        `json:"autoLogin"`
	Proxy            ProxyConfig `json:"proxy"`
}

type LoginResponse struct {
	Account      PublicAccount  `json:"account"`
	Libraries    []emby.Library `json:"libraries"`
	LibraryError string         `json:"libraryError,omitempty"`
}

type SelectAccountResponse struct {
	Account      PublicAccount  `json:"account"`
	Libraries    []emby.Library `json:"libraries"`
	LibraryError string         `json:"libraryError,omitempty"`
	NeedsLogin   bool           `json:"needsLogin"`
	Message      string         `json:"message,omitempty"`
}

type UpdateProxyRequest struct {
	AccountID string      `json:"accountId"`
	Proxy     ProxyConfig `json:"proxy"`
}

func NewService(configService *config.Service, credentialService *security.CredentialService, embyClient *emby.Client) (*Service, error) {
	service := &Service{
		config:      configService,
		credentials: credentialService,
		emby:        embyClient,
		store: accountStore{
			Version:  1,
			Accounts: []Account{},
		},
	}
	if err := service.config.LoadJSON(accountsFile, &service.store); err != nil {
		return nil, err
	}
	if service.store.Version == 0 {
		service.store.Version = 1
	}
	if service.store.Accounts == nil {
		service.store.Accounts = []Account{}
	}
	return service, nil
}

func (s *Service) ListAccounts() []PublicAccount {
	s.mu.Lock()
	defer s.mu.Unlock()

	accounts := make([]PublicAccount, 0, len(s.store.Accounts))
	for _, account := range s.store.Accounts {
		accounts = append(accounts, publicAccount(account))
	}
	return accounts
}

func (s *Service) Login(ctx context.Context, request LoginRequest) (*LoginResponse, error) {
	normalizedType := normalizeType(request.Type)
	if normalizedType != SourceTypeEmby {
		return nil, fmt.Errorf("%s is not supported yet", normalizedType)
	}
	if request.AutoLogin {
		request.RememberPassword = true
	}
	proxy, err := validateProxy(request.Proxy)
	if err != nil {
		return nil, err
	}
	endpoint, err := emby.NormalizeEndpoint(request.Endpoint)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(request.Username) == "" {
		return nil, fmt.Errorf("username is required")
	}
	if request.Password == "" {
		return nil, fmt.Errorf("password is required")
	}

	loginResult, err := s.emby.AuthenticateByName(ctx, emby.LoginRequest{
		Endpoint: endpoint,
		Username: request.Username,
		Password: request.Password,
	})
	if err != nil {
		return nil, err
	}

	displayName := strings.TrimSpace(request.DisplayName)
	username := strings.TrimSpace(request.Username)
	if loginResult.Username != "" {
		username = loginResult.Username
	}
	if displayName == "" {
		displayName = username + " @ " + endpoint
	}

	var encryptedPassword *security.EncryptedCredential
	accessToken := ""
	if request.RememberPassword {
		encryptedPassword, err = s.credentials.Encrypt(request.Password)
		if err != nil {
			return nil, err
		}
		accessToken = loginResult.AccessToken
	}

	now := time.Now().UTC().Format(time.RFC3339)
	account := Account{
		ID:                uuid.NewString(),
		Type:              SourceTypeEmby,
		Endpoint:          endpoint,
		DisplayName:       displayName,
		Username:          username,
		UserID:            loginResult.UserID,
		ServerName:        loginResult.ServerName,
		AccessToken:       accessToken,
		EncryptedPassword: encryptedPassword,
		RememberPassword:  request.RememberPassword,
		AutoLogin:         request.AutoLogin && request.RememberPassword,
		Proxy:             proxy,
		LastLoginAt:       now,
		LastUsedAt:        now,
	}

	s.mu.Lock()
	account = s.upsertLocked(account)
	if err := s.saveLocked(); err != nil {
		s.mu.Unlock()
		return nil, err
	}
	s.mu.Unlock()

	libraries, libraryErr := s.emby.GetUserViews(ctx, endpoint, loginResult.UserID, loginResult.AccessToken)
	response := &LoginResponse{
		Account:   publicAccount(account),
		Libraries: libraries,
	}
	if libraryErr != nil {
		response.LibraryError = libraryErr.Error()
	}
	return response, nil
}

func (s *Service) SelectAccount(ctx context.Context, id string) (*SelectAccountResponse, error) {
	s.mu.Lock()
	index := s.findIndexByIDLocked(id)
	if index < 0 {
		s.mu.Unlock()
		return nil, fmt.Errorf("account not found")
	}
	account := s.store.Accounts[index]
	now := time.Now().UTC().Format(time.RFC3339)
	account.LastUsedAt = now
	s.store.Accounts[index] = account
	if err := s.saveLocked(); err != nil {
		s.mu.Unlock()
		return nil, err
	}
	s.mu.Unlock()

	response := &SelectAccountResponse{
		Account: publicAccount(account),
	}
	if account.Type != SourceTypeEmby {
		response.NeedsLogin = true
		response.Message = fmt.Sprintf("%s is not supported yet", account.Type)
		return response, nil
	}
	if !account.AutoLogin {
		response.NeedsLogin = true
		response.Message = "Please log in to continue."
		return response, nil
	}
	password, err := s.credentials.Decrypt(account.EncryptedPassword)
	if err != nil {
		response.NeedsLogin = true
		response.Message = "Saved credentials cannot be decrypted. Please log in again."
		return response, nil
	}
	if password == "" {
		response.NeedsLogin = true
		response.Message = "This account does not have a saved password. Please log in again."
		return response, nil
	}

	loginResult, err := s.emby.AuthenticateByName(ctx, emby.LoginRequest{
		Endpoint: account.Endpoint,
		Username: account.Username,
		Password: password,
	})
	if err != nil {
		response.NeedsLogin = true
		response.Message = err.Error()
		return response, nil
	}

	account.UserID = loginResult.UserID
	account.Username = loginResult.Username
	account.ServerName = loginResult.ServerName
	if account.RememberPassword {
		account.AccessToken = loginResult.AccessToken
	}
	account.LastLoginAt = now
	account.LastUsedAt = now
	s.mu.Lock()
	account = s.upsertLocked(account)
	saveErr := s.saveLocked()
	s.mu.Unlock()
	if saveErr != nil {
		return nil, saveErr
	}

	libraries, libraryErr := s.emby.GetUserViews(ctx, account.Endpoint, loginResult.UserID, loginResult.AccessToken)
	response.Account = publicAccount(account)
	response.Libraries = libraries
	if libraryErr != nil {
		response.LibraryError = libraryErr.Error()
	}
	return response, nil
}

func (s *Service) DeleteAccount(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	index := s.findIndexByIDLocked(id)
	if index < 0 {
		return fmt.Errorf("account not found")
	}
	s.store.Accounts = append(s.store.Accounts[:index], s.store.Accounts[index+1:]...)
	return s.saveLocked()
}

func (s *Service) GetAccount(id string) (Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	index := s.findIndexByIDLocked(id)
	if index < 0 {
		return Account{}, fmt.Errorf("account not found")
	}
	return s.store.Accounts[index], nil
}

func (s *Service) UpdateProxy(request UpdateProxyRequest) (PublicAccount, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	index := s.findIndexByIDLocked(request.AccountID)
	if index < 0 {
		return PublicAccount{}, fmt.Errorf("account not found")
	}
	proxy, err := validateProxy(request.Proxy)
	if err != nil {
		return PublicAccount{}, err
	}
	s.store.Accounts[index].Proxy = proxy
	if err := s.saveLocked(); err != nil {
		return PublicAccount{}, err
	}
	return publicAccount(s.store.Accounts[index]), nil
}

func (s *Service) upsertLocked(account Account) Account {
	for index, existing := range s.store.Accounts {
		if existing.Type == account.Type && sameFold(existing.Endpoint, account.Endpoint) && sameFold(existing.Username, account.Username) {
			account.ID = existing.ID
			s.store.Accounts[index] = account
			return account
		}
	}
	s.store.Accounts = append(s.store.Accounts, account)
	return account
}

func (s *Service) findIndexByIDLocked(id string) int {
	for index, account := range s.store.Accounts {
		if account.ID == id {
			return index
		}
	}
	return -1
}

func (s *Service) saveLocked() error {
	return s.config.SaveJSON(accountsFile, s.store)
}

func publicAccount(account Account) PublicAccount {
	return PublicAccount{
		ID:               account.ID,
		Type:             account.Type,
		Endpoint:         account.Endpoint,
		DisplayName:      account.DisplayName,
		Username:         account.Username,
		UserID:           account.UserID,
		ServerName:       account.ServerName,
		RememberPassword: account.RememberPassword,
		AutoLogin:        account.AutoLogin,
		Proxy:            account.Proxy,
		LastLoginAt:      account.LastLoginAt,
		LastUsedAt:       account.LastUsedAt,
		CanAutoLogin:     account.AutoLogin && account.EncryptedPassword != nil,
	}
}

func normalizeProxy(proxy ProxyConfig) ProxyConfig {
	proxy.URL = strings.TrimSpace(proxy.URL)
	if proxy.URL == "" {
		proxy.Enabled = false
	}
	return proxy
}

func validateProxy(proxy ProxyConfig) (ProxyConfig, error) {
	proxy = normalizeProxy(proxy)
	if !proxy.Enabled {
		return proxy, nil
	}
	parsed, err := url.Parse(proxy.URL)
	if err != nil {
		return ProxyConfig{}, fmt.Errorf("proxy url is not valid")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return ProxyConfig{}, fmt.Errorf("proxy only supports http:// or https://")
	}
	if parsed.User != nil {
		return ProxyConfig{}, fmt.Errorf("proxy username and password are not supported yet")
	}
	if parsed.Host == "" {
		return ProxyConfig{}, fmt.Errorf("proxy host is required")
	}
	return proxy, nil
}

func normalizeType(sourceType SourceType) SourceType {
	switch strings.ToLower(strings.TrimSpace(string(sourceType))) {
	case "emby":
		return SourceTypeEmby
	case "webdav":
		return SourceTypeWebDav
	case "smb":
		return SourceTypeSMB
	default:
		return sourceType
	}
}

func sameFold(left string, right string) bool {
	return strings.EqualFold(strings.TrimSpace(left), strings.TrimSpace(right))
}
