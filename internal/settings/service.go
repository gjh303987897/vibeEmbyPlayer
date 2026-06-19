package settings

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"

	"vibeEmbyPlayer/internal/config"
)

const settingsFile = "settings.json"

type Service struct {
	mu     sync.Mutex
	config *config.Service
	store  Store
}

type Store struct {
	Version int         `json:"version"`
	MPV     MPVSettings `json:"mpv"`
}

type MPVSettings struct {
	Path string `json:"path"`
}

type MPVStatus struct {
	Path       string `json:"path"`
	Found      bool   `json:"found"`
	Version    string `json:"version"`
	Error      string `json:"error,omitempty"`
	FromPATH   bool   `json:"fromPath"`
	Configured bool   `json:"configured"`
}

func NewService(configService *config.Service) (*Service, error) {
	service := &Service{
		config: configService,
		store: Store{
			Version: 1,
		},
	}
	if err := service.config.LoadJSON(settingsFile, &service.store); err != nil {
		return nil, err
	}
	if service.store.Version == 0 {
		service.store.Version = 1
	}
	return service, nil
}

func (s *Service) GetMPVSettings() MPVSettings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.MPV
}

func (s *Service) SaveMPVPath(path string) (MPVStatus, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.store.MPV.Path = strings.TrimSpace(path)
	if err := s.config.SaveJSON(settingsFile, s.store); err != nil {
		return MPVStatus{}, err
	}
	return CheckMPVPath(s.store.MPV.Path)
}

func (s *Service) FindMPVInPATH() (MPVStatus, error) {
	status, err := FindMPVInPATH()
	if err != nil {
		return status, err
	}
	s.mu.Lock()
	s.store.MPV.Path = status.Path
	saveErr := s.config.SaveJSON(settingsFile, s.store)
	s.mu.Unlock()
	if saveErr != nil {
		return MPVStatus{}, saveErr
	}
	status.Configured = true
	return status, nil
}

func (s *Service) CheckConfiguredMPV() MPVStatus {
	path := s.GetMPVSettings().Path
	status, _ := CheckMPVPath(path)
	return status
}

func FindMPVInPATH() (MPVStatus, error) {
	path, err := exec.LookPath("mpv")
	if err != nil {
		status := MPVStatus{Error: "mpv was not found in PATH", FromPATH: true}
		return status, errors.New(status.Error)
	}
	status, err := CheckMPVPath(path)
	status.FromPATH = true
	return status, err
}

func CheckMPVPath(path string) (MPVStatus, error) {
	path = strings.TrimSpace(path)
	status := MPVStatus{Path: path, Configured: path != ""}
	if path == "" {
		status.Error = "mpv path is empty"
		return status, errors.New(status.Error)
	}
	output, err := exec.Command(path, "--version").CombinedOutput()
	if err != nil {
		status.Error = strings.TrimSpace(string(output))
		if status.Error == "" {
			status.Error = err.Error()
		}
		return status, fmt.Errorf("check mpv: %s", status.Error)
	}
	status.Found = true
	status.Version = firstLine(string(output))
	return status, nil
}

func firstLine(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if index := strings.IndexAny(value, "\r\n"); index >= 0 {
		return value[:index]
	}
	return value
}
