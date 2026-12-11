package main

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/mod/semver"
	"github.com/schollz/progressbar/v3"
)

type GHRelease struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`

	client *http.Client
	owner  string
	repos  string
	apiURL string
}

func NewGHRelease(owner, repos string) *GHRelease {
	return &GHRelease{
		client: &http.Client{Timeout: 60 * time.Second},
		owner: owner,
		repos: repos,
	}
}

func (r *GHRelease) assetURL(archiveName string) (string, error) {
	for _, a := range r.Assets {
		if a.Name == archiveName {
			return a.BrowserDownloadURL, nil
		}
	}
	return "", fmt.Errorf("archiv %s not found in version %s", archiveName, r.TagName)
}

func (r *GHRelease) Update(archiveName, destDir string) error {
	if err := ensureClient(r); err != nil {
		return fmt.Errorf("%v",err)
	}

	if len(r.Assets) == 0 {
		return fmt.Errorf("There is no link to download, r.Aseets is 0")
	}

	downloadURL, err := r.assetURL(archiveName)
	if err != nil {
		return err
	}

	
	tmpZip, err := os.CreateTemp("", "update-*.zip")
	if err != nil {
		return fmt.Errorf("create temp-file: %w", err)
	}
	tmpPath := tmpZip.Name()
	defer os.Remove(tmpPath)

	if err := r.downloadFile(downloadURL, tmpZip); err != nil {
		tmpZip.Close()
		return fmt.Errorf("dowloading update: %w", err)
	}
	if err := tmpZip.Close(); err != nil {
		return err
	}

	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("%v", err)
	}
	oldExePath := exePath + ".old"

	if err := os.Remove(oldExePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("delete old archiv %s: %v", oldExePath, err)
	}

	err = os.Rename(exePath, oldExePath)
	if err != nil {
		return fmt.Errorf("%v", err)
	}

	if err := r.unzipOverwriteAll(tmpPath, destDir); err != nil {
		return fmt.Errorf("unzip file: %v", err)
	}

	// fmt.Println("Update is done successfully!\n")
	return nil
}

func (r *GHRelease) GetLatest() error {
	if err := ensureClient(r); err != nil {
		return fmt.Errorf("%v", err)
	}

	r.apiURL = fmt.Sprintf("https://api.github.com/repos/%s/%s/releases/latest", r.owner, r.repos)
	req, err := http.NewRequest(http.MethodGet, r.apiURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", r.repos+"-updater")

	resp, err := r.client.Do(req)
	if err != nil {
		return fmt.Errorf("call to GitHub API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GitHub API return status: %d", resp.StatusCode)
	}

	var fetched GHRelease
	if err := json.NewDecoder(resp.Body).Decode(&fetched); err != nil {
		return fmt.Errorf("parse JSON-release: %w", err)
	}

	r.TagName = fetched.TagName
	r.Assets = fetched.Assets
	return nil
}

func (r *GHRelease) downloadFile(url string, dst *os.File) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "go-cli-updater")

	resp, err := r.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%d", resp.StatusCode)
	}

	// _, err = io.Copy(dst, resp.Body)

	bar := progressbar.DefaultBytes(resp.ContentLength,"downloading")

	_, err = io.Copy(io.MultiWriter(dst, bar), resp.Body)
	fmt.Println()

	return err
}

func (r *GHRelease) unzipOverwriteAll(zipPath, destDir string) error {
	zipReader, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zipReader.Close()

	cleanDest := filepath.Clean(destDir)

	for _, f := range zipReader.File {
		targetPath := filepath.Join(cleanDest, filepath.FromSlash(f.Name))

		// Защита от выхода за пределы целевой директории
		if !strings.HasPrefix(filepath.Clean(targetPath)+string(os.PathSeparator), cleanDest+string(os.PathSeparator)) {
			return fmt.Errorf("Unvalid path: %s", f.Name)
		}

		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(targetPath, os.ModePerm); err != nil {
				return err
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(targetPath), os.ModePerm); err != nil {
			return err
		}

		if err := r.writeZipEntry(f, targetPath); err != nil {
			return err
		}
	}

	return nil
}

func (r *GHRelease) writeZipEntry(f *zip.File, targetPath string) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	mode := f.Mode()
	if mode == 0 {
		mode = 0644
	}

	out, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}

	if _, err := io.Copy(out, rc); err != nil {
		out.Close()
		return err
	}

	return out.Close()
}

func (r *GHRelease) IsNeedUpdate() (bool, error) {
	if err := ensureClient(r); err != nil {
		return false, fmt.Errorf("%v",err)
	}

	if err := r.GetLatest(); err != nil {
		return false, err
	}

	if !semver.IsValid(localVersion) {
		return false, fmt.Errorf("local version is'nt valid")
	}

	if !semver.IsValid(r.TagName) {
		return false, fmt.Errorf("remote version is'nt valid")
	}

	switch semver.Compare(r.TagName, localVersion) {
	case 1:
		return true, nil
	case 0:
		return false, nil
	case -1:
		fmt.Printf("Warning! Local version %q is newer than remote %q\n", localVersion, r.TagName)
		return false, nil
	}

	return false, nil
}

func ensureClient(r *GHRelease) error { // helper
	if r == nil || r.client == nil {
		return fmt.Errorf("Client is'nt initialize yet, use: NewGHRelease()")
	}
	return nil
}
