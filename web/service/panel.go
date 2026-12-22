package service

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"z-ui/logger"
)

type PanelService struct {
}

type panelRelease struct {
	TagName string `json:"tag_name"`
}

func (s *PanelService) GetLatestVersion() (string, error) {
	req, err := http.NewRequest(http.MethodGet, "https://api.github.com/repos/JamesZheng201141/z-ui/releases/latest", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "z-ui")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("获取 z-ui 最新版本失败: HTTP %d", resp.StatusCode)
	}

	release := &panelRelease{}
	if err = json.NewDecoder(resp.Body).Decode(release); err != nil {
		return "", err
	}
	if err = validateReleaseVersion(release.TagName); err != nil {
		return "", err
	}
	return release.TagName, nil
}

func stageFileCopy(source string, target string, mode fs.FileMode) (stagedFile, error) {
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return stagedFile{}, err
	}
	sourceFile, err := os.Open(source)
	if err != nil {
		return stagedFile{}, err
	}
	defer sourceFile.Close()

	tempFile, err := os.CreateTemp(filepath.Dir(target), "."+filepath.Base(target)+".update-*")
	if err != nil {
		return stagedFile{}, err
	}
	tempPath := tempFile.Name()
	_, copyErr := io.Copy(tempFile, sourceFile)
	closeErr := tempFile.Close()
	if copyErr != nil {
		_ = os.Remove(tempPath)
		return stagedFile{}, copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tempPath)
		return stagedFile{}, closeErr
	}
	if err = os.Chmod(tempPath, mode); err != nil {
		_ = os.Remove(tempPath)
		return stagedFile{}, err
	}
	return stagedFile{tempPath: tempPath, targetPath: target}, nil
}

func (s *PanelService) stageUpdate(version string) ([]stagedFile, string, error) {
	if runtime.GOOS != "linux" {
		return nil, "", fmt.Errorf("z-ui 自动更新仅支持 Linux")
	}
	if err := validateReleaseVersion(version); err != nil {
		return nil, "", err
	}
	if _, err := exec.LookPath("systemctl"); err != nil {
		return nil, "", fmt.Errorf("未找到 systemctl，无法更新 z-ui 服务")
	}
	if runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64" {
		return nil, "", fmt.Errorf("不支持的 z-ui 架构: %s", runtime.GOARCH)
	}

	archiveFile, err := os.CreateTemp("", "z-ui-panel-*.tar.gz")
	if err != nil {
		return nil, "", err
	}
	archivePath := archiveFile.Name()
	defer os.Remove(archivePath)

	url := fmt.Sprintf(
		"https://github.com/JamesZheng201141/z-ui/releases/download/%s/z-ui-linux-%s.tar.gz",
		version,
		runtime.GOARCH,
	)
	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Get(url)
	if err != nil {
		archiveFile.Close()
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		archiveFile.Close()
		return nil, "", fmt.Errorf("下载 z-ui %s 失败: HTTP %d", version, resp.StatusCode)
	}
	if _, err = io.Copy(archiveFile, resp.Body); err != nil {
		archiveFile.Close()
		return nil, "", err
	}
	if err = archiveFile.Close(); err != nil {
		return nil, "", err
	}

	stageDir, err := os.MkdirTemp("", "z-ui-panel-stage-*")
	if err != nil {
		return nil, "", err
	}
	defer os.RemoveAll(stageDir)

	archive, err := os.Open(archivePath)
	if err != nil {
		return nil, "", err
	}
	defer archive.Close()
	gzipReader, err := gzip.NewReader(archive)
	if err != nil {
		return nil, "", err
	}
	defer gzipReader.Close()

	releaseNames := map[string]string{
		"z-ui/z-ui":         "z-ui",
		"z-ui/z-ui.sh":      "z-ui.sh",
		"z-ui/z-ui.service": "z-ui.service",
	}
	extracted := make(map[string]bool, len(releaseNames))
	tarReader := tar.NewReader(gzipReader)
	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, "", err
		}
		localName, ok := releaseNames[header.Name]
		if !ok || header.Typeflag != tar.TypeReg {
			continue
		}
		file, err := os.OpenFile(filepath.Join(stageDir, localName), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
		if err != nil {
			return nil, "", err
		}
		_, copyErr := io.Copy(file, tarReader)
		closeErr := file.Close()
		if copyErr != nil {
			return nil, "", copyErr
		}
		if closeErr != nil {
			return nil, "", closeErr
		}
		extracted[header.Name] = true
	}
	for name := range releaseNames {
		if !extracted[name] {
			return nil, "", fmt.Errorf("z-ui 安装包缺少 %s", name)
		}
	}

	executable, err := os.Executable()
	if err != nil {
		return nil, "", err
	}
	targets := []struct {
		source string
		target string
		mode   fs.FileMode
	}{
		{filepath.Join(stageDir, "z-ui"), executable, 0755},
		{filepath.Join(stageDir, "z-ui.sh"), "/usr/local/z-ui/z-ui.sh", 0755},
		{filepath.Join(stageDir, "z-ui.sh"), "/usr/bin/z-ui", 0755},
		{filepath.Join(stageDir, "z-ui.service"), "/etc/systemd/system/z-ui.service", 0644},
	}

	staged := make([]stagedFile, 0, len(targets))
	cleanup := func() {
		for _, file := range staged {
			_ = os.Remove(file.tempPath)
		}
	}
	for _, target := range targets {
		file, err := stageFileCopy(target.source, target.target, target.mode)
		if err != nil {
			cleanup()
			return nil, "", err
		}
		staged = append(staged, file)
	}
	return staged, executable, nil
}

func (s *PanelService) UpdatePanel(version string) error {
	staged, executable, err := s.stageUpdate(version)
	if err != nil {
		return err
	}
	if err = commitStagedFiles(staged); err != nil {
		return err
	}
	if output, err := exec.Command("systemctl", "daemon-reload").CombinedOutput(); err != nil {
		return fmt.Errorf("重新加载 systemd 失败: %v: %s", err, string(output))
	}

	logger.Infof("z-ui updated to %s, executable: %s", version, executable)
	go func() {
		time.Sleep(2 * time.Second)
		if err := exec.Command("systemctl", "restart", "z-ui").Run(); err != nil {
			logger.Error("restart z-ui after update failed:", err)
		}
	}()
	return nil
}

func (s *PanelService) RestartPanel(delay time.Duration) error {
	p, err := os.FindProcess(syscall.Getpid())
	if err != nil {
		return err
	}
	go func() {
		time.Sleep(delay)
		err := p.Signal(syscall.SIGHUP)
		if err != nil {
			logger.Error("send signal SIGHUP failed:", err)
		}
	}()
	return nil
}
