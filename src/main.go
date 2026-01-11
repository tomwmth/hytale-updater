package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/adrg/xdg"
)

func main() {
	if err := mainWithError(); err != nil {
		log.Fatalf("[Error] %v", err)
	}
}

func mainWithError() error {
	// This path seems to be harcoded into the launcher
	baseDir, err := xdg.DataFile("Hytale")
	if err != nil {
		return err
	}

	manifest, err := FetchLauncherManifest()
	if err != nil {
		return err
	}

	var archDownloads ArchitectureDownloads
	switch runtime.GOOS {
	// Try Linux on Unix operating systems, even if not officially supported
	case "linux", "openbsd", "freebsd", "netbsd", "dragonfly", "solaris", "illumos", "plan9":
		archDownloads = manifest.Downloads.Linux
	default:
		return fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
	}

	var launcherDownload *LauncherDownload
	switch runtime.GOARCH {
	case "amd64":
		launcherDownload = archDownloads.AMD64
	// Hypixel does not build an ARM binary for Linux, but maybe one day they will
	case "arm64":
		launcherDownload = archDownloads.ARM64
	default:
		return fmt.Errorf("unsupported architecture: %s", runtime.GOARCH)
	}
	if launcherDownload == nil {
		return fmt.Errorf("unsupported operating system and architecture combination: %s on %s", runtime.GOOS, runtime.GOARCH)
	}

	destinationDir := filepath.Join(baseDir, "install", "release", "package", "launcher", manifest.Version)
	destinationBinary := filepath.Join(destinationDir, "hytale-launcher")
	if !FileExists(destinationBinary) {
		archiveFile, err := DownloadFromURL(launcherDownload.URL, launcherDownload.Hash)
		if err != nil {
			return err
		}
		defer os.Remove(*archiveFile)

		err = ExtractZip(*archiveFile, destinationDir)
		if err != nil {
			return err
		}
	}

	command := exec.Command(destinationBinary)
	command.Args = os.Args
	command.Env = append(os.Environ(), "WEBKIT_DISABLE_COMPOSITING_MODE=1")
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr

	err = command.Run()
	if err != nil {
		return err
	}

	return nil
}
