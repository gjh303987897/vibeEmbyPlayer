package player

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"vibeEmbyPlayer/internal/emby"
	"vibeEmbyPlayer/internal/settings"
	"vibeEmbyPlayer/internal/stats"
	"vibeEmbyPlayer/internal/streamproxy"
)

type Service struct {
	mu       sync.Mutex
	settings *settings.Service
	emby     *emby.Client
	stats    *stats.Service
	proxy    *streamproxy.Service
	current  *session
}

type StartRequest struct {
	AccountID     string `json:"accountId"`
	ItemID        string `json:"itemId"`
	ItemName      string `json:"itemName"`
	MediaSourceID string `json:"mediaSourceId"`
}

type StartContext struct {
	Auth    emby.AuthContext
	Item    emby.ItemDetail
	MPVPath string
}

type StartResponse struct {
	SessionID int64  `json:"sessionId"`
	LocalURL  string `json:"localUrl"`
	Message   string `json:"message"`
}

type session struct {
	id            int64
	streamID      string
	itemID        string
	auth          emby.AuthContext
	cmd           *exec.Cmd
	ipcPath       string
	startedAt     time.Time
	stopOnce      sync.Once
	done          chan struct{}
	positionTicks int64
}

func NewService(settingsService *settings.Service, embyClient *emby.Client, statsService *stats.Service, proxyService *streamproxy.Service) *Service {
	return &Service{
		settings: settingsService,
		emby:     embyClient,
		stats:    statsService,
		proxy:    proxyService,
	}
}

func (s *Service) Start(ctx context.Context, request StartRequest, start StartContext) (*StartResponse, error) {
	s.mu.Lock()
	if s.current != nil {
		s.mu.Unlock()
		return nil, fmt.Errorf("another video is already playing; stop the current playback before starting a new one")
	}
	s.mu.Unlock()

	mpvPath := strings.TrimSpace(start.MPVPath)
	if mpvPath == "" {
		mpvPath = s.settings.GetMPVSettings().Path
	}
	status, err := settings.CheckMPVPath(mpvPath)
	if err != nil || !status.Found {
		return nil, fmt.Errorf("mpv is not available: %s", status.Error)
	}

	mediaSourceID := request.MediaSourceID
	if mediaSourceID == "" && len(start.Item.MediaSources) > 0 {
		mediaSourceID = start.Item.MediaSources[0].ID
	}
	targetURL, headers, err := s.emby.DirectPlayURL(start.Auth, request.ItemID, mediaSourceID)
	if err != nil {
		return nil, err
	}

	sessionID, err := s.stats.StartSession(stats.SessionStart{
		AccountID: request.AccountID,
		ItemID:    request.ItemID,
		ItemName:  request.ItemName,
	})
	if err != nil {
		return nil, err
	}

	streamID := uuid.NewString()
	localURL, err := s.proxy.Register(ctx, streamproxy.Stream{
		ID:        streamID,
		TargetURL: targetURL,
		Headers:   headers,
		Proxy: streamproxy.ProxyConfig{
			Enabled: start.Auth.Proxy.Enabled,
			URL:     start.Auth.Proxy.URL,
		},
		OnBytes: func(bytes int64) {
			s.stats.AddBytes(sessionID, bytes)
		},
	})
	if err != nil {
		_ = s.stats.EndSession(sessionID)
		return nil, err
	}

	ipcPath := ipcPath(streamID)
	cmd := exec.CommandContext(ctx, mpvPath, "--input-ipc-server="+ipcPath, "--force-window=yes", "--idle=yes", localURL)
	if err := cmd.Start(); err != nil {
		s.proxy.Unregister(streamID)
		_ = s.stats.EndSession(sessionID)
		return nil, fmt.Errorf("start mpv: %w", err)
	}

	current := &session{
		id:        sessionID,
		streamID:  streamID,
		itemID:    request.ItemID,
		auth:      start.Auth,
		cmd:       cmd,
		ipcPath:   ipcPath,
		startedAt: time.Now(),
		done:      make(chan struct{}),
	}
	s.mu.Lock()
	if s.current != nil {
		s.mu.Unlock()
		current.stopOnce.Do(func() {
			close(current.done)
			_ = s.stats.EndSession(current.id)
			s.proxy.Unregister(current.streamID)
			if current.cmd != nil && current.cmd.Process != nil {
				_ = current.cmd.Process.Kill()
				_ = current.cmd.Wait()
			}
		})
		return nil, fmt.Errorf("another video is already playing; stop the current playback before starting a new one")
	}
	s.current = current
	s.mu.Unlock()

	_ = s.emby.ReportPlaybackStart(ctx, start.Auth, emby.PlaybackStartRequest{ItemID: request.ItemID})
	go s.waitForExit(current)
	go s.progressLoop(current)

	return &StartResponse{SessionID: sessionID, LocalURL: localURL, Message: "Playback started"}, nil
}

func (s *Service) Stop(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stopLocked()
}

func (s *Service) stopLocked() error {
	if s.current == nil {
		return nil
	}
	current := s.current
	s.current = nil
	current.stopOnce.Do(func() {
		close(current.done)
		_ = s.emby.ReportPlaybackStopped(context.Background(), current.auth, emby.PlaybackStopRequest{
			ItemID:        current.itemID,
			PositionTicks: current.positionTicks,
		})
		_ = s.stats.EndSession(current.id)
		s.proxy.Unregister(current.streamID)
		if current.cmd != nil && current.cmd.Process != nil {
			_ = current.cmd.Process.Kill()
		}
	})
	return nil
}

func (s *Service) waitForExit(current *session) {
	_ = current.cmd.Wait()
	s.mu.Lock()
	if s.current == current {
		s.current = nil
	}
	s.mu.Unlock()
	current.stopOnce.Do(func() {
		close(current.done)
		_ = s.emby.ReportPlaybackStopped(context.Background(), current.auth, emby.PlaybackStopRequest{
			ItemID:        current.itemID,
			PositionTicks: current.positionTicks,
		})
		_ = s.stats.EndSession(current.id)
		s.proxy.Unregister(current.streamID)
	})
}

func (s *Service) progressLoop(current *session) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-current.done:
			return
		case <-ticker.C:
			position := s.readPosition(current)
			current.positionTicks = int64(position * 10000000)
			_ = s.emby.ReportPlaybackProgress(context.Background(), current.auth, emby.PlaybackProgressRequest{
				ItemID:        current.itemID,
				PositionTicks: current.positionTicks,
			})
		}
	}
}

func (s *Service) readPosition(current *session) float64 {
	return time.Since(current.startedAt).Seconds()
}

func ipcPath(id string) string {
	if runtime.GOOS == "windows" {
		return `\\.\pipe\vibe-emby-player-` + id
	}
	return filepath.Join(os.TempDir(), "vibe-emby-player-"+id+".sock")
}
