package main

const endpoint = "https://launcher.hytale.com/version/release/launcher.json"

type LauncherDownload struct {
	URL  string `json:"url"`
	Hash string `json:"sha256"`
}

type ArchitectureDownloads struct {
	AMD64 *LauncherDownload `json:"amd64"`
	ARM64 *LauncherDownload `json:"arm64"`
}

type LauncherManifest struct {
	Version   string `json:"version"`
	Downloads struct {
		Windows ArchitectureDownloads `json:"windows"`
		MacOS   ArchitectureDownloads `json:"darwin"`
		Linux   ArchitectureDownloads `json:"linux"`
	} `json:"download_url"`
}

func FetchLauncherManifest() (*LauncherManifest, error) {
	manifest, err := GetJSONFromURL[LauncherManifest](endpoint)
	if err != nil {
		return nil, err
	}
	return manifest, nil
}
