package totp

import (
	"testing"
	"time"
)

// RFC 6238 测试向量：seed "12345678901234567890"，T=59 时 SHA1 8 位结果为 94287082。
func TestValidateRFCVector(t *testing.T) {
	secret := b32.EncodeToString([]byte("12345678901234567890"))
	// 6 位验证码取 8 位结果的后 6 位
	at := time.Unix(59, 0).Add(0)
	if !Validate(secret, "287082", at) {
		t.Fatalf("expected 287082 to be valid at T=59")
	}
	if Validate(secret, "287083", at) {
		t.Fatalf("expected wrong code to be invalid")
	}
}
