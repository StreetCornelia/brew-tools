package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

const override = "SPOTIFY_CLI_PATH"

func main() {
	path, err := locate()
	if err != nil {
		fmt.Fprintln(os.Stderr, "spcli:", err)
		os.Exit(127)
	}
	if err := forward(path, os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "spcli: cannot run %s: %v\n", path, err)
		os.Exit(126)
	}
}

func locate() (string, error) {
	paths := candidates(runtime.GOOS)
	if path := os.Getenv(override); path != "" {
		if !filepath.IsAbs(path) {
			return "", fmt.Errorf("%s must be an absolute path", override)
		}
		paths = []string{path}
	}
	self, _ := os.Executable()
	info, _ := os.Stat(self)
	for _, path := range paths {
		if !filepath.IsAbs(path) {
			continue // Skip missing environment roots.
		}
		file, err := os.Stat(path)
		if err != nil || !file.Mode().IsRegular() {
			continue
		}
		if info != nil && os.SameFile(info, file) {
			return "", fmt.Errorf("%s points back to spcli", path)
		}
		return path, nil
	}
	return "", fmt.Errorf("Spotify helper not found in %q. Set %s to its absolute path", paths, override)
}

func candidates(platform string) []string {
	home, _ := os.UserHomeDir()
	switch platform {
	case "darwin":
		const helper = "Applications/Spotify.app/Contents/MacOS/spotify_cli"
		return []string{"/" + helper, filepath.Join(home, helper)}
	case "windows":
		return []string{
			filepath.Join(os.Getenv("APPDATA"), "Spotify", "spotify_cli.exe"),
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Spotify", "spotify_cli.exe"),
			filepath.Join(os.Getenv("ProgramFiles"), "Spotify", "spotify_cli.exe"),
		}
	default:
		return []string{
			"/usr/share/spotify/spotify_cli",
			"/opt/spotify/spotify_cli",
			"/snap/spotify/current/usr/share/spotify/spotify_cli",
			"/var/lib/snapd/snap/spotify/current/usr/share/spotify/spotify_cli",
		}
	}
}
