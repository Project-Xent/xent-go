package common

import (
	"os"
	"path/filepath"
	"runtime"

	"github.com/Project-Xent/xent-go"
)

const wallpaperPath = `C:\Windows\Web\Wallpaper\Windows\img0.jpg`

func firstExisting(paths ...string) string {
	for _, p := range paths {
		if p == "" {
			continue
		}
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func assetPath(name string) string {
	var envPath, exePath, srcPath string
	if dir := os.Getenv("GALLERY_ASSETS"); dir != "" {
		envPath = filepath.Join(dir, name)
	}
	if exe, err := os.Executable(); err == nil {
		exePath = filepath.Join(filepath.Dir(exe), "assets", name)
	}
	if _, file, _, ok := runtime.Caller(0); ok {
		srcPath = filepath.Join(filepath.Dir(filepath.Dir(file)), "assets", name)
	}
	return firstExisting(
		envPath,
		filepath.Join("examples", "gallery", "assets", name),
		filepath.Join("assets", name),
		exePath,
		srcPath,
	)
}

func Asset(name string) uint64 {
	p := assetPath(name)
	if p == "" {
		return 0
	}
	return xent.ImageSource(p)
}

func Wallpaper() uint64 {
	if _, err := os.Stat(wallpaperPath); err == nil {
		return xent.ImageSource(wallpaperPath)
	}
	return Asset("frame.png")
}
