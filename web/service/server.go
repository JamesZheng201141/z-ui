package service

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/shirou/gopsutil/cpu"
	"github.com/shirou/gopsutil/disk"
	"github.com/shirou/gopsutil/host"
	"github.com/shirou/gopsutil/load"
	"github.com/shirou/gopsutil/mem"
	"github.com/shirou/gopsutil/net"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"time"
	"z-ui/logger"
	"z-ui/util/sys"
	"z-ui/xray"
)

type ProcessState string

const (
	Running ProcessState = "running"
	Stop    ProcessState = "stop"
	Error   ProcessState = "error"
)

type Status struct {
	T   time.Time `json:"-"`
	Cpu float64   `json:"cpu"`
	Mem struct {
		Current uint64 `json:"current"`
		Total   uint64 `json:"total"`
	} `json:"mem"`
	Swap struct {
		Current uint64 `json:"current"`
		Total   uint64 `json:"total"`
	} `json:"swap"`
	Disk struct {
		Current uint64 `json:"current"`
		Total   uint64 `json:"total"`
	} `json:"disk"`
	Xray struct {
		State    ProcessState `json:"state"`
		ErrorMsg string       `json:"errorMsg"`
		Version  string       `json:"version"`
	} `json:"xray"`
	Uptime   uint64    `json:"uptime"`
	Loads    []float64 `json:"loads"`
	TcpCount int       `json:"tcpCount"`
	UdpCount int       `json:"udpCount"`
	NetIO    struct {
		Up   uint64 `json:"up"`
		Down uint64 `json:"down"`
	} `json:"netIO"`
	NetTraffic struct {
		Sent uint64 `json:"sent"`
		Recv uint64 `json:"recv"`
	} `json:"netTraffic"`
}

type Release struct {
	TagName string `json:"tag_name"`
}

type stagedFile struct {
	tempPath   string
	targetPath string
}

type ServerService struct {
	xrayService XrayService
}

func (s *ServerService) GetStatus(lastStatus *Status) *Status {
	now := time.Now()
	status := &Status{
		T: now,
	}

	percents, err := cpu.Percent(0, false)
	if err != nil {
		logger.Warning("get cpu percent failed:", err)
	} else {
		status.Cpu = percents[0]
	}

	upTime, err := host.Uptime()
	if err != nil {
		logger.Warning("get uptime failed:", err)
	} else {
		status.Uptime = upTime
	}

	memInfo, err := mem.VirtualMemory()
	if err != nil {
		logger.Warning("get virtual memory failed:", err)
	} else {
		status.Mem.Current = memInfo.Used
		status.Mem.Total = memInfo.Total
	}

	swapInfo, err := mem.SwapMemory()
	if err != nil {
		logger.Warning("get swap memory failed:", err)
	} else {
		status.Swap.Current = swapInfo.Used
		status.Swap.Total = swapInfo.Total
	}

	distInfo, err := disk.Usage("/")
	if err != nil {
		logger.Warning("get dist usage failed:", err)
	} else {
		status.Disk.Current = distInfo.Used
		status.Disk.Total = distInfo.Total
	}

	avgState, err := load.Avg()
	if err != nil {
		logger.Warning("get load avg failed:", err)
	} else {
		status.Loads = []float64{avgState.Load1, avgState.Load5, avgState.Load15}
	}

	ioStats, err := net.IOCounters(false)
	if err != nil {
		logger.Warning("get io counters failed:", err)
	} else if len(ioStats) > 0 {
		ioStat := ioStats[0]
		status.NetTraffic.Sent = ioStat.BytesSent
		status.NetTraffic.Recv = ioStat.BytesRecv

		if lastStatus != nil {
			duration := now.Sub(lastStatus.T)
			seconds := float64(duration) / float64(time.Second)
			up := uint64(float64(status.NetTraffic.Sent-lastStatus.NetTraffic.Sent) / seconds)
			down := uint64(float64(status.NetTraffic.Recv-lastStatus.NetTraffic.Recv) / seconds)
			status.NetIO.Up = up
			status.NetIO.Down = down
		}
	} else {
		logger.Warning("can not find io counters")
	}

	status.TcpCount, err = sys.GetTCPCount()
	if err != nil {
		logger.Warning("get tcp connections failed:", err)
	}

	status.UdpCount, err = sys.GetUDPCount()
	if err != nil {
		logger.Warning("get udp connections failed:", err)
	}

	if s.xrayService.IsXrayRunning() {
		status.Xray.State = Running
		status.Xray.ErrorMsg = ""
	} else {
		err := s.xrayService.GetXrayErr()
		if err != nil {
			status.Xray.State = Error
		} else {
			status.Xray.State = Stop
		}
		status.Xray.ErrorMsg = s.xrayService.GetXrayResult()
	}
	status.Xray.Version = s.xrayService.GetXrayVersion()

	return status
}

func (s *ServerService) GetXrayVersions() ([]string, error) {
	url := "https://api.github.com/repos/XTLS/Xray-core/releases"
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("get xray versions failed: HTTP %d", resp.StatusCode)
	}

	defer resp.Body.Close()
	buffer := bytes.NewBuffer(make([]byte, 8192))
	buffer.Reset()
	_, err = buffer.ReadFrom(resp.Body)
	if err != nil {
		return nil, err
	}

	releases := make([]Release, 0)
	err = json.Unmarshal(buffer.Bytes(), &releases)
	if err != nil {
		return nil, err
	}
	versions := make([]string, 0, len(releases))
	for _, release := range releases {
		versions = append(versions, release.TagName)
	}
	return versions, nil
}

var versionPattern = regexp.MustCompile(`^v[0-9A-Za-z._-]+$`)

func validateReleaseVersion(version string) error {
	if !versionPattern.MatchString(version) {
		return fmt.Errorf("invalid release version: %s", version)
	}
	return nil
}

func getXrayAssetName() (string, error) {
	osName := runtime.GOOS
	arch := runtime.GOARCH

	switch osName {
	case "darwin":
		osName = "macos"
	}

	switch arch {
	case "amd64":
		arch = "64"
	case "arm64":
		arch = "arm64-v8a"
	default:
		return "", fmt.Errorf("unsupported Xray architecture: %s", runtime.GOARCH)
	}

	return fmt.Sprintf("Xray-%s-%s.zip", osName, arch), nil
}

func (s *ServerService) stageXrayUpdate(version string) ([]stagedFile, error) {
	if err := validateReleaseVersion(version); err != nil {
		return nil, err
	}
	assetName, err := getXrayAssetName()
	if err != nil {
		return nil, err
	}

	archivePath := filepath.Join(os.TempDir(), fmt.Sprintf("z-ui-xray-%s.zip", version))
	_ = os.Remove(archivePath)
	archiveFile, err := os.Create(archivePath)
	if err != nil {
		return nil, err
	}
	defer os.Remove(archivePath)

	url := fmt.Sprintf("https://github.com/XTLS/Xray-core/releases/download/%s/%s", version, assetName)
	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Get(url)
	if err != nil {
		archiveFile.Close()
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		archiveFile.Close()
		return nil, fmt.Errorf("download Xray %s failed: HTTP %d", version, resp.StatusCode)
	}
	if _, err = io.Copy(archiveFile, resp.Body); err != nil {
		archiveFile.Close()
		return nil, err
	}
	if err = archiveFile.Close(); err != nil {
		return nil, err
	}

	reader, err := zip.OpenReader(archivePath)
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	targets := []struct {
		name   string
		target string
		mode   fs.FileMode
	}{
		{"xray", xray.GetBinaryPath(), 0755},
		{"geosite.dat", xray.GetGeositePath(), 0644},
		{"geoip.dat", xray.GetGeoipPath(), 0644},
	}
	filesByName := make(map[string]*zip.File, len(reader.File))
	for _, file := range reader.File {
		filesByName[file.Name] = file
	}

	staged := make([]stagedFile, 0, len(targets))
	cleanup := func() {
		for _, file := range staged {
			_ = os.Remove(file.tempPath)
		}
	}
	for _, target := range targets {
		source := filesByName[target.name]
		if source == nil {
			cleanup()
			return nil, fmt.Errorf("Xray archive is missing %s", target.name)
		}
		if err = os.MkdirAll(filepath.Dir(target.target), 0755); err != nil {
			cleanup()
			return nil, err
		}
		tempFile, err := os.CreateTemp(filepath.Dir(target.target), "."+filepath.Base(target.target)+".update-*")
		if err != nil {
			cleanup()
			return nil, err
		}
		tempPath := tempFile.Name()
		sourceReader, err := source.Open()
		if err == nil {
			_, err = io.Copy(tempFile, sourceReader)
			sourceReader.Close()
		}
		closeErr := tempFile.Close()
		if err == nil {
			err = closeErr
		}
		if err == nil {
			err = os.Chmod(tempPath, target.mode)
		}
		if err != nil {
			_ = os.Remove(tempPath)
			cleanup()
			return nil, err
		}
		staged = append(staged, stagedFile{tempPath: tempPath, targetPath: target.target})
	}
	return staged, nil
}

func commitStagedFiles(files []stagedFile) error {
	for i, file := range files {
		if err := os.Rename(file.tempPath, file.targetPath); err != nil {
			for _, remaining := range files[i:] {
				_ = os.Remove(remaining.tempPath)
			}
			return err
		}
	}
	return nil
}

func (s *ServerService) InstallXray(version string) error {
	staged, err := s.stageXrayUpdate(version)
	if err != nil {
		return err
	}
	return commitStagedFiles(staged)
}

func (s *ServerService) UpdateXray(version string) error {
	staged, err := s.stageXrayUpdate(version)
	if err != nil {
		return err
	}

	s.xrayService.StopXray()
	defer func() {
		err := s.xrayService.RestartXray(true)
		if err != nil {
			logger.Error("start xray failed:", err)
		}
	}()

	return commitStagedFiles(staged)
}
