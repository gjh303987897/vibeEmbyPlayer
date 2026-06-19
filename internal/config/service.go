package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const configDirName = "config"

type Service struct {
	workingDir string
	baseDir    string
}

func NewService() (*Service, error) {
	wd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("get working directory: %w", err)
	}
	return &Service{workingDir: wd, baseDir: filepath.Join(wd, configDirName)}, nil
}

func (s *Service) Path(name string) string {
	return filepath.Join(s.baseDir, name)
}

func (s *Service) WorkingPath(parts ...string) string {
	elements := append([]string{s.workingDir}, parts...)
	return filepath.Join(elements...)
}

func (s *Service) LoadJSON(name string, target any) error {
	path := s.Path(name)
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read config %s: %w", name, err)
	}
	if len(data) == 0 {
		return nil
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("parse config %s: %w", name, err)
	}
	return nil
}

func (s *Service) SaveJSON(name string, value any) error {
	if err := os.MkdirAll(s.baseDir, 0o755); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal config %s: %w", name, err)
	}
	path := s.Path(name)
	tempPath := path + ".tmp"
	if err := os.WriteFile(tempPath, data, 0o600); err != nil {
		return fmt.Errorf("write temp config %s: %w", name, err)
	}
	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf("replace config %s: %w", name, err)
	}
	return nil
}
