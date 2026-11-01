package service

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/oschwald/geoip2-golang"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
	gnet "github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/process"
	"github.com/spf13/viper"
)

// ---------------- GeoIP ----------------

type IPCheckResult struct {
	CityName       string  `json:"cityname"`
	Subdivisions   string  `json:"subdivisions"`
	CountryName    string  `json:"countryName"`
	CountryISOCode string  `json:"countryISOCode"`
	TimeZone       string  `json:"timezone"`
	Latitude       float64 `json:"latitude"`
	Longitude      float64 `json:"longitude"`
}

type GeoIPService interface {
	CheckIP(ip string) (IPCheckResult, error)
}

func NewGeoIPService(conf *viper.Viper) GeoIPService {
	return &geoIPService{path: conf.GetString("data.geoip.mmdb_path")}
}

type geoIPService struct {
	path string
	once sync.Once
	db   *geoip2.Reader
	err  error
}

func (s *geoIPService) open() (*geoip2.Reader, error) {
	s.once.Do(func() {
		if strings.TrimSpace(s.path) == "" {
			s.err = errors.New("GeoIP 数据库未配置")
			return
		}
		s.db, s.err = geoip2.Open(s.path)
	})
	return s.db, s.err
}

func (s *geoIPService) CheckIP(ip string) (IPCheckResult, error) {
	var result IPCheckResult
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return result, errors.New("无效的 IP 地址")
	}
	db, err := s.open()
	if err != nil {
		return result, err
	}
	record, err := db.City(parsed)
	if err != nil {
		return result, err
	}
	if record.Country.IsoCode == "" && len(record.City.Names) == 0 {
		return result, errors.New("未找到该 IP 的数据")
	}
	result.CityName = localizedName(record.City.Names)
	if len(record.Subdivisions) > 0 {
		result.Subdivisions = localizedName(record.Subdivisions[0].Names)
	}
	result.CountryName = localizedName(record.Country.Names)
	result.CountryISOCode = record.Country.IsoCode
	result.TimeZone = record.Location.TimeZone
	result.Latitude = record.Location.Latitude
	result.Longitude = record.Location.Longitude
	return result, nil
}

func localizedName(names map[string]string) string {
	if value, ok := names["zh-CN"]; ok && value != "" {
		return value
	}
	return names["en"]
}

// ---------------- S3 随机图片 ----------------

type S3Service interface {
	GetRandomFileURL() (string, error)
}

func NewS3Service(conf *viper.Viper) S3Service {
	return &s3Service{
		cfg: s3Config{
			Endpoint:    conf.GetString("data.s3.endpoint"),
			AccessPoint: conf.GetString("data.s3.access_point"),
			AccessKey:   conf.GetString("data.s3.access_key"),
			SecretKey:   conf.GetString("data.s3.secret_key"),
			Bucket:      conf.GetString("data.s3.bucket"),
			Region:      conf.GetString("data.s3.region"),
			DisableSSL:  conf.GetBool("data.s3.disable_ssl"),
		},
	}
}

type s3Config struct {
	Endpoint    string
	AccessPoint string
	AccessKey   string
	SecretKey   string
	Bucket      string
	Region      string
	DisableSSL  bool
}

type s3Service struct {
	cfg  s3Config
	once sync.Once
	svc  *s3.Client
	err  error
}

type hostModifierTransport struct {
	transport http.RoundTripper
}

func (t *hostModifierTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Host = req.URL.Hostname()
	return t.transport.RoundTrip(req)
}

func (s *s3Service) client() (*s3.Client, error) {
	s.once.Do(func() {
		if strings.TrimSpace(s.cfg.Endpoint) == "" || strings.TrimSpace(s.cfg.Bucket) == "" {
			s.err = errors.New("S3 存储未配置")
			return
		}
		endpointURL, err := url.Parse(s.cfg.Endpoint)
		if err != nil {
			s.err = fmt.Errorf("无效的 S3 endpoint: %w", err)
			return
		}
		_ = endpointURL
		awsCfg := aws.Config{
			Region: s.cfg.Region,
			EndpointResolver: aws.EndpointResolverFunc(func(service, region string) (aws.Endpoint, error) {
				return aws.Endpoint{URL: s.cfg.Endpoint}, nil
			}),
			Credentials: aws.NewCredentialsCache(
				credentials.NewStaticCredentialsProvider(s.cfg.AccessKey, s.cfg.SecretKey, ""),
			),
			HTTPClient: &http.Client{
				Transport: &hostModifierTransport{
					transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: s.cfg.DisableSSL}},
				},
			},
		}
		s.svc = s3.NewFromConfig(awsCfg, func(o *s3.Options) { o.UsePathStyle = true })
	})
	return s.svc, s.err
}

func (s *s3Service) GetRandomFileURL() (string, error) {
	client, err := s.client()
	if err != nil {
		return "", err
	}
	resp, err := client.ListObjectsV2(context.Background(), &s3.ListObjectsV2Input{
		Bucket: aws.String(s.cfg.Bucket),
	})
	if err != nil {
		return "", fmt.Errorf("列出对象失败: %w", err)
	}
	if len(resp.Contents) == 0 {
		return "", fmt.Errorf("存储桶 '%s' 为空", s.cfg.Bucket)
	}
	selected := resp.Contents[rand.Intn(len(resp.Contents))]
	accessPointURL, err := url.Parse(s.cfg.AccessPoint)
	if err != nil || s.cfg.AccessPoint == "" {
		return fmt.Sprintf("%s/%s/%s", strings.TrimSuffix(s.cfg.Endpoint, "/"), s.cfg.Bucket, *selected.Key), nil
	}
	return accessPointURL.ResolveReference(&url.URL{Path: "/" + s.cfg.Bucket + "/" + *selected.Key}).String(), nil
}

// ---------------- 系统信息 ----------------

type SystemService interface {
	Get() ([]byte, error)
}

func NewSystemService() SystemService {
	return &systemService{}
}

type systemService struct{}

type SystemInfo struct {
	Timestamp   string           `json:"timestamp"`
	HostInfo    HostInfo         `json:"host_info"`
	CPUInfo     CPUInfo          `json:"cpu_info"`
	MemoryInfo  MemoryInfo       `json:"memory_info"`
	DiskInfo    []DiskInfo       `json:"disk_info"`
	NetworkInfo []NetworkInfo    `json:"network_info"`
	ProcessInfo []ProcessSummary `json:"process_info"`
	GoRuntime   GoRuntimeInfo    `json:"go_runtime"`
}

type HostInfo struct {
	Hostname        string `json:"hostname"`
	Uptime          uint64 `json:"uptime"`
	OS              string `json:"os"`
	Platform        string `json:"platform"`
	PlatformVersion string `json:"platform_version"`
	KernelVersion   string `json:"kernel_version"`
	KernelArch      string `json:"kernel_arch"`
}

type CPUInfo struct {
	PhysicalCores int       `json:"physical_cores"`
	LogicalCores  int       `json:"logical_cores"`
	CPUModel      string    `json:"cpu_model"`
	UsagePercent  []float64 `json:"usage_percent"`
}

type MemoryInfo struct {
	Total       uint64  `json:"total"`
	Available   uint64  `json:"available"`
	Used        uint64  `json:"used"`
	UsedPercent float64 `json:"used_percent"`
	Free        uint64  `json:"free"`
}

type DiskInfo struct {
	Device      string  `json:"device"`
	Mountpoint  string  `json:"mountpoint"`
	Fstype      string  `json:"fstype"`
	Total       uint64  `json:"total"`
	Free        uint64  `json:"free"`
	Used        uint64  `json:"used"`
	UsedPercent float64 `json:"used_percent"`
}

type NetworkInfo struct {
	Name        string `json:"name"`
	BytesSent   uint64 `json:"bytes_sent"`
	BytesRecv   uint64 `json:"bytes_recv"`
	PacketsSent uint64 `json:"packets_sent"`
	PacketsRecv uint64 `json:"packets_recv"`
	IsUp        bool   `json:"is_up"`
}

type ProcessSummary struct {
	PID           int32   `json:"pid"`
	Name          string  `json:"name"`
	CPUPercent    float64 `json:"cpu_percent"`
	MemoryPercent float32 `json:"memory_percent"`
	Status        string  `json:"status"`
	CreateTime    int64   `json:"create_time"`
}

type GoRuntimeInfo struct {
	GoVersion    string `json:"go_version"`
	NumCPU       int    `json:"num_cpu"`
	NumGoroutine int    `json:"num_goroutine"`
	NumCgoCall   int64  `json:"num_cgo_call"`
}

func (s *systemService) Get() ([]byte, error) {
	var info SystemInfo
	info.Timestamp = time.Now().Format(time.RFC3339)
	if h, err := host.Info(); err == nil {
		info.HostInfo = HostInfo{
			Hostname: h.Hostname, Uptime: h.Uptime, OS: h.OS, Platform: h.Platform,
			PlatformVersion: h.PlatformVersion, KernelVersion: h.KernelVersion, KernelArch: h.KernelArch,
		}
	}
	if percent, err := cpu.Percent(time.Second, true); err == nil {
		physical, _ := cpu.Counts(false)
		logical, _ := cpu.Counts(true)
		model := ""
		if cpus, err := cpu.Info(); err == nil && len(cpus) > 0 {
			model = cpus[0].ModelName
		}
		info.CPUInfo = CPUInfo{PhysicalCores: physical, LogicalCores: logical, CPUModel: model, UsagePercent: percent}
	}
	if v, err := mem.VirtualMemory(); err == nil {
		info.MemoryInfo = MemoryInfo{
			Total: v.Total, Available: v.Available, Used: v.Used, UsedPercent: v.UsedPercent, Free: v.Free,
		}
	}
	info.DiskInfo = make([]DiskInfo, 0)
	if partitions, err := disk.Partitions(false); err == nil {
		for _, p := range partitions {
			if p.Fstype == "" || p.Fstype == "squashfs" || p.Fstype == "overlay" || p.Fstype == "tmpfs" {
				continue
			}
			usage, err := disk.Usage(p.Mountpoint)
			if err != nil {
				continue
			}
			info.DiskInfo = append(info.DiskInfo, DiskInfo{
				Device: p.Device, Mountpoint: p.Mountpoint, Fstype: p.Fstype,
				Total: usage.Total, Free: usage.Free, Used: usage.Used, UsedPercent: usage.UsedPercent,
			})
		}
	}
	info.NetworkInfo = make([]NetworkInfo, 0)
	if interfaces, err := gnet.Interfaces(); err == nil {
		if counters, err := gnet.IOCounters(true); err == nil {
			counterMap := make(map[string]gnet.IOCountersStat)
			for _, c := range counters {
				counterMap[c.Name] = c
			}
			for _, iface := range interfaces {
				c, ok := counterMap[iface.Name]
				if !ok {
					continue
				}
				isUp := false
				for _, flag := range iface.Flags {
					if flag == "up" {
						isUp = true
						break
					}
				}
				info.NetworkInfo = append(info.NetworkInfo, NetworkInfo{
					Name: iface.Name, BytesSent: c.BytesSent, BytesRecv: c.BytesRecv,
					PacketsSent: c.PacketsSent, PacketsRecv: c.PacketsRecv, IsUp: isUp,
				})
			}
		}
	}
	info.ProcessInfo = make([]ProcessSummary, 0)
	if processes, err := process.Processes(); err == nil {
		for i, p := range processes {
			if i >= 10 {
				break
			}
			name, _ := p.Name()
			cpuPercent, _ := p.CPUPercent()
			memPercent, _ := p.MemoryPercent()
			status, _ := p.Status()
			createTime, _ := p.CreateTime()
			info.ProcessInfo = append(info.ProcessInfo, ProcessSummary{
				PID: p.Pid, Name: name, CPUPercent: cpuPercent, MemoryPercent: memPercent,
				Status: strings.Join(status, ","), CreateTime: createTime,
			})
		}
	}
	info.GoRuntime = GoRuntimeInfo{
		GoVersion: runtime.Version(), NumCPU: runtime.NumCPU(),
		NumGoroutine: runtime.NumGoroutine(), NumCgoCall: runtime.NumCgoCall(),
	}
	return json.MarshalIndent(info, "", "  ")
}
