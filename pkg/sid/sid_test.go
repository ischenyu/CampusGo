package sid

import "testing"

func TestFallbackMachineIDEnv(t *testing.T) {
	t.Setenv("SONYFLAKE_MACHINE_ID", "12345")
	id, err := fallbackMachineID()
	if err != nil {
		t.Fatalf("fallbackMachineID() error = %v", err)
	}
	if id != 12345 {
		t.Fatalf("fallbackMachineID() = %d, want 12345", id)
	}
}

func TestFallbackMachineIDRandom(t *testing.T) {
	t.Setenv("SONYFLAKE_MACHINE_ID", "")
	id, err := fallbackMachineID()
	if err != nil {
		t.Fatalf("fallbackMachineID() error = %v", err)
	}
	// uint16 天然在 0-65535 范围内，这里主要验证不会返回错误。
	_ = id
}

func TestNewSidGeneratesUniqueIDs(t *testing.T) {
	// 本地通常走默认私有 IP 路径；Vercel 上走 fallback，二者都不应 panic。
	s := NewSid()
	if s == nil {
		t.Fatal("NewSid() returned nil")
	}
	first, err := s.GenUint64()
	if err != nil {
		t.Fatalf("GenUint64() error = %v", err)
	}
	second, err := s.GenUint64()
	if err != nil {
		t.Fatalf("GenUint64() error = %v", err)
	}
	if first == second {
		t.Fatalf("GenUint64() returned duplicate id %d", first)
	}
	str, err := s.GenString()
	if err != nil {
		t.Fatalf("GenString() error = %v", err)
	}
	if str == "" {
		t.Fatal("GenString() returned empty string")
	}
}
