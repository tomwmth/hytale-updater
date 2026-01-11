package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var httpClient = &http.Client{
	Transport: &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     false,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		ResponseHeaderTimeout: 15 * time.Second,
	},
}

func GetJSONFromURL[T any](url string) (*T, error) {
	bytes, err := GetBytesFromURL(url)
	if err != nil {
		return nil, err
	}

	return FromJSON[T](bytes)
}

func GetBytesFromURL(url string) ([]byte, error) {
	res, err := httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("request returned non-successful status code: %s", res.Status)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	return body, nil
}

func DownloadFromURL(url string, expectedHash string) (*string, error) {
	split := strings.Split(url, "/")
	fileName := split[len(split)-1]

	file, err := os.CreateTemp("", fileName)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	res, err := httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	hasher := sha256.New()

	_, err = io.Copy(io.MultiWriter(file, hasher), res.Body)
	if err != nil {
		return nil, err
	}

	computedHash := hex.EncodeToString(hasher.Sum(nil))
	if !strings.EqualFold(expectedHash, computedHash) {
		os.Remove(file.Name())
		return nil, fmt.Errorf("invalid hash: expected %s, computed %s", expectedHash, computedHash)
	}

	filePath := file.Name()
	return &filePath, nil
}

func FileExists(path string) bool {
	_, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false
	}
	return err == nil
}

func VerifyHash(path string, expectedHash string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()

	hasher := sha256.New()

	_, err = io.Copy(hasher, file)
	if err != nil {
		return false
	}

	computedHash := hex.EncodeToString(hasher.Sum(nil))
	println(expectedHash)
	println(computedHash)
	return strings.EqualFold(expectedHash, computedHash)
}

func ExtractZip(zipPath string, destinationDir string) error {
	archiveReader, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}

	for _, sourceFile := range archiveReader.File {
		fileMode := sourceFile.Mode()
		destinationPath := filepath.Clean(filepath.Join(destinationDir, sourceFile.Name))

		if sourceFile.FileInfo().IsDir() {
			err := os.MkdirAll(destinationPath, fileMode)
			if err != nil {
				return err
			}
			continue
		}

		err = os.MkdirAll(filepath.Dir(destinationPath), 0o755)
		if err != nil {
			return err
		}

		sourceReader, err := sourceFile.Open()
		if err != nil {
			return err
		}
		defer sourceReader.Close()

		destinationFile, err := os.OpenFile(destinationPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, fileMode)
		if err != nil {
			return err
		}
		defer destinationFile.Close()

		_, err = io.Copy(destinationFile, sourceReader)
		if err != nil {
			return err
		}
	}

	return nil
}
