package helper

import (
	"os"
	"path/filepath"
	"runtime"

	"github.com/koderschol/vintarax/config"
)

func GetUserDataDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	var baseDir string

	switch runtime.GOOS {
	case "windows": // Windows
		if localAppData := os.Getenv("LOCALAPPDATA"); localAppData != "" {
			baseDir = localAppData
		} else {
			baseDir = filepath.Join(home, "AppData", "Local")
		}
	case "darwin": // macOS
		baseDir = filepath.Join(home, "Library", "Application Support")
	default: // linux, bsd, etc
		if xdgData := os.Getenv("XDG_DATA_HOME"); xdgData != "" {
			baseDir = xdgData
		} else {
			baseDir = filepath.Join(home, ".local", "share")
		}
	}

	return baseDir, nil
}

func GetAppDir() (string, error) {
	cfg := config.Load()

	userDataDir, err := GetUserDataDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(userDataDir, cfg.APPName), nil
}
