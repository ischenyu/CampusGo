package service

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/spf13/viper"
	"github.com/wenlng/go-captcha/captcha"
	v1 "github.com/ischenyu/campus-go/api/v1"
)

const (
	captchaDefaultTTL  = 180 * time.Second
	captchaMaxEntries  = 5000
	captchaImageWidth  = 300
	captchaImageHeight = 240
)

// CaptchaService 行为验证码（点选）服务：内存保存校验点，登录时一次性校验。
type CaptchaService interface {
	Required() bool
	Generate(ctx context.Context) (*v1.CaptchaData, error)
	Verify(ctx context.Context, key string, points []v1.CaptchaPoint) error
}

type captchaEntry struct {
	dots     map[int]captcha.CharDot
	expireAt time.Time
}

type captchaService struct {
	enabled bool
	ttl     time.Duration
	mu      sync.Mutex
	store   map[string]*captchaEntry
}

func NewCaptchaService(conf *viper.Viper) CaptchaService {
	enabled := true
	if conf != nil && conf.IsSet("security.captcha.enabled") {
		enabled = conf.GetBool("security.captcha.enabled")
	}
	ttl := captchaDefaultTTL
	if conf != nil {
		if seconds := conf.GetInt("security.captcha.expire"); seconds > 0 {
			ttl = time.Duration(seconds) * time.Second
		}
	}
	return &captchaService{
		enabled: enabled,
		ttl:     ttl,
		store:   make(map[string]*captchaEntry),
	}
}

func (s *captchaService) Required() bool {
	return s.enabled
}

func (s *captchaService) Generate(ctx context.Context) (*v1.CaptchaData, error) {
	dots, image, thumb, key, err := captcha.GetCaptcha().Generate()
	if err != nil {
		return nil, errors.New("验证码生成失败，请稍后重试")
	}
	now := time.Now()
	s.mu.Lock()
	for k, v := range s.store {
		if now.After(v.expireAt) {
			delete(s.store, k)
		}
	}
	// 防止异常流量把内存撑满：超出上限时直接清空，旧验证码失效重新获取即可。
	if len(s.store) >= captchaMaxEntries {
		s.store = make(map[string]*captchaEntry)
	}
	s.store[key] = &captchaEntry{dots: dots, expireAt: now.Add(s.ttl)}
	s.mu.Unlock()

	return &v1.CaptchaData{
		Key:      key,
		Image:    image,
		Thumb:    thumb,
		Total:    len(dots),
		Width:    captchaImageWidth,
		Height:   captchaImageHeight,
		ExpireIn: int(s.ttl.Seconds()),
		Enabled:  s.enabled,
	}, nil
}

func (s *captchaService) Verify(ctx context.Context, key string, points []v1.CaptchaPoint) error {
	key = strings.TrimSpace(key)
	if key == "" {
		return errors.New("请先完成登录安全验证；若页面未显示验证码，请强制刷新页面后重试")
	}
	now := time.Now()
	s.mu.Lock()
	entry, ok := s.store[key]
	// 验证码一次性使用，无论成功失败都从存储中移除。
	delete(s.store, key)
	s.mu.Unlock()
	if !ok {
		return errors.New("验证码已失效，请重新验证")
	}
	if now.After(entry.expireAt) {
		return errors.New("验证码已过期，请重新验证")
	}
	if len(entry.dots) == 0 || len(points) != len(entry.dots) {
		return errors.New("验证码验证失败，请重新验证")
	}
	expected := make([]captcha.CharDot, 0, len(entry.dots))
	for _, dot := range entry.dots {
		expected = append(expected, dot)
	}
	used := make([]bool, len(expected))
	matched := 0
	for _, p := range points {
		for i, dot := range expected {
			if used[i] {
				continue
			}
			// padding 给移动端点击留出容错空间。
			if captcha.CheckPointDistWithPadding(int64(p.X), int64(p.Y), int64(dot.Dx), int64(dot.Dy), int64(dot.Width), int64(dot.Height), 8) {
				used[i] = true
				matched++
				break
			}
		}
	}
	if matched != len(expected) {
		return errors.New("验证码验证失败，请重新验证")
	}
	return nil
}
