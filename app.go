package main

import (
	"context"
	"errors"

	"vibeEmbyPlayer/internal/account"
	"vibeEmbyPlayer/internal/config"
	"vibeEmbyPlayer/internal/emby"
	"vibeEmbyPlayer/internal/player"
	"vibeEmbyPlayer/internal/security"
	"vibeEmbyPlayer/internal/settings"
	"vibeEmbyPlayer/internal/stats"
	"vibeEmbyPlayer/internal/streamproxy"
)

var errNeedLogin = errors.New("account credentials are not saved; please log in again")

type App struct {
	ctx      context.Context
	accounts *account.Service
	emby     *emby.Client
	settings *settings.Service
	stats    *stats.Service
	player   *player.Service
}

func NewApp() (*App, error) {
	configService, err := config.NewService()
	if err != nil {
		return nil, err
	}
	credentialService, err := security.NewCredentialService()
	if err != nil {
		return nil, err
	}
	embyClient := emby.NewClient()
	accountService, err := account.NewService(configService, credentialService, embyClient)
	if err != nil {
		return nil, err
	}
	settingsService, err := settings.NewService(configService)
	if err != nil {
		return nil, err
	}
	statsService, err := stats.NewService(configService)
	if err != nil {
		return nil, err
	}
	streamProxy := streamproxy.NewService()
	playerService := player.NewService(settingsService, embyClient, statsService, streamProxy)
	return &App{
		accounts: accountService,
		emby:     embyClient,
		settings: settingsService,
		stats:    statsService,
		player:   playerService,
	}, nil
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) ListAccounts() []account.PublicAccount {
	return a.accounts.ListAccounts()
}

func (a *App) Login(request account.LoginRequest) (*account.LoginResponse, error) {
	return a.accounts.Login(a.ctx, request)
}

func (a *App) SelectAccount(id string) (*account.SelectAccountResponse, error) {
	return a.accounts.SelectAccount(a.ctx, id)
}

func (a *App) DeleteAccount(id string) error {
	return a.accounts.DeleteAccount(id)
}

func (a *App) UpdateAccountProxy(request account.UpdateProxyRequest) (account.PublicAccount, error) {
	return a.accounts.UpdateProxy(request)
}

func (a *App) GetContinueWatching(accountID string) ([]emby.ItemSummary, error) {
	auth, err := a.authContext(accountID)
	if err != nil {
		return nil, err
	}
	return a.emby.GetContinueWatching(a.ctx, auth, 12)
}

func (a *App) GetLibraryItems(accountID string, query emby.ItemsQuery) (*emby.PagedItems, error) {
	auth, err := a.authContext(accountID)
	if err != nil {
		return nil, err
	}
	return a.emby.GetLibraryItems(a.ctx, auth, query)
}

func (a *App) GetItemDetail(accountID string, itemID string) (*emby.ItemDetail, error) {
	auth, err := a.authContext(accountID)
	if err != nil {
		return nil, err
	}
	return a.emby.GetItemDetail(a.ctx, auth, itemID)
}

func (a *App) StartPlayback(request player.StartRequest) (*player.StartResponse, error) {
	auth, err := a.authContext(request.AccountID)
	if err != nil {
		return nil, err
	}
	detail, err := a.emby.GetItemDetail(a.ctx, auth, request.ItemID)
	if err != nil {
		return nil, err
	}
	itemName := request.ItemName
	if itemName == "" {
		itemName = detail.Name
	}
	request.ItemName = itemName
	return a.player.Start(a.ctx, request, player.StartContext{
		Auth: auth,
		Item: *detail,
	})
}

func (a *App) StopPlayback() error {
	return a.player.Stop(a.ctx)
}

func (a *App) GetStatsSummary() (stats.Summary, error) {
	return a.stats.Summary()
}

func (a *App) GetMPVStatus() settings.MPVStatus {
	return a.settings.CheckConfiguredMPV()
}

func (a *App) SaveMPVPath(path string) (settings.MPVStatus, error) {
	return a.settings.SaveMPVPath(path)
}

func (a *App) FindMPVInPATH() (settings.MPVStatus, error) {
	return a.settings.FindMPVInPATH()
}

func (a *App) authContext(accountID string) (emby.AuthContext, error) {
	stored, err := a.accounts.GetAccount(accountID)
	if err != nil {
		return emby.AuthContext{}, err
	}
	if stored.AccessToken == "" {
		return emby.AuthContext{}, errNeedLogin
	}
	return emby.AuthContext{
		Endpoint:    stored.Endpoint,
		UserID:      stored.UserID,
		AccessToken: stored.AccessToken,
		Proxy: emby.ProxyConfig{
			Enabled: stored.Proxy.Enabled,
			URL:     stored.Proxy.URL,
		},
	}, nil
}
