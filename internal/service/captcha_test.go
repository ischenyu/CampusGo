package service

import (
	"context"
	"testing"

	"github.com/spf13/viper"
	v1 "github.com/ischenyu/campus-go/api/v1"
)

func newTestCaptchaService(enabled bool) (*captchaService, CaptchaService) {
	conf := viper.New()
	conf.Set("security.captcha.enabled", enabled)
	conf.Set("security.captcha.expire", 180)
	svc := NewCaptchaService(conf)
	return svc.(*captchaService), svc
}

// pointsFromDots 根据服务端保存的校验点生成「正确」的点击坐标（取字符区域中心）。
func pointsFromDots(svc *captchaService, key string) []v1.CaptchaPoint {
	entry := svc.store[key]
	points := make([]v1.CaptchaPoint, 0, len(entry.dots))
	for _, dot := range entry.dots {
		points = append(points, v1.CaptchaPoint{
			X: dot.Dx + dot.Width/2,
			Y: dot.Dy - dot.Height/2,
		})
	}
	return points
}

func TestCaptchaGenerateAndVerifySuccess(t *testing.T) {
	impl, svc := newTestCaptchaService(true)
	data, err := svc.Generate(context.Background())
	if err != nil {
		t.Fatalf("generate captcha: %v", err)
	}
	if data.Key == "" || data.Image == "" || data.Thumb == "" || data.Total <= 0 {
		t.Fatalf("unexpected captcha data: %+v", data)
	}
	points := pointsFromDots(impl, data.Key)
	if len(points) != data.Total {
		t.Fatalf("points count %d != total %d", len(points), data.Total)
	}
	if err := svc.Verify(context.Background(), data.Key, points); err != nil {
		t.Fatalf("verify correct points: %v", err)
	}
	// 验证码一次性使用，第二次校验必须失败。
	if err := svc.Verify(context.Background(), data.Key, points); err == nil {
		t.Fatal("expected one-time captcha to fail on second verify")
	}
}

func TestCaptchaVerifyWrongPoints(t *testing.T) {
	_, svc := newTestCaptchaService(true)
	data, err := svc.Generate(context.Background())
	if err != nil {
		t.Fatalf("generate captcha: %v", err)
	}
	points := make([]v1.CaptchaPoint, 0, data.Total)
	for i := 0; i < data.Total; i++ {
		points = append(points, v1.CaptchaPoint{X: -1, Y: -1})
	}
	if err := svc.Verify(context.Background(), data.Key, points); err == nil {
		t.Fatal("expected wrong points to fail verification")
	}
}

func TestCaptchaDisabled(t *testing.T) {
	_, svc := newTestCaptchaService(false)
	if svc.Required() {
		t.Fatal("captcha should be disabled")
	}
}
