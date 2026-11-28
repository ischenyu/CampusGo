package sid

import (
	"crypto/rand"
	"encoding/binary"
	"hash/fnv"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/sony/sonyflake"
)

type Sid struct {
	sf *sonyflake.Sonyflake
}

func NewSid() *Sid {
	// 本地/传统服务器通常能从私有网卡获取 MachineID；Vercel 等 Serverless
	// 容器没有私有 IP，默认的 NewSonyflake 会返回 nil，因此这里回退到
	// SONYFLAKE_MACHINE_ID 或随机 16 位 MachineID。
	sf := sonyflake.NewSonyflake(sonyflake.Settings{})
	if sf == nil {
		sf = sonyflake.NewSonyflake(sonyflake.Settings{MachineID: fallbackMachineID})
	}
	if sf == nil {
		panic("sonyflake not created")
	}
	return &Sid{sf}
}

func (s Sid) GenString() (string, error) {
	id, err := s.sf.NextID()
	if err != nil {
		return "", err
	}
	return IntToBase62(int(id)), nil
}

func (s Sid) GenUint64() (uint64, error) {
	return s.sf.NextID()
}

// fallbackMachineID 为没有私有网卡的环境生成 MachineID。
// 可通过 SONYFLAKE_MACHINE_ID（0-65535）显式指定；未指定时随机生成，
// 对多实例部署来说冲突概率极低。
func fallbackMachineID() (uint16, error) {
	if raw := strings.TrimSpace(os.Getenv("SONYFLAKE_MACHINE_ID")); raw != "" {
		if id, err := strconv.ParseUint(raw, 10, 16); err == nil {
			return uint16(id), nil
		}
	}

	var buf [2]byte
	if _, err := rand.Read(buf[:]); err == nil {
		return binary.BigEndian.Uint16(buf[:]), nil
	}

	// crypto/rand 不可用时，退化为 hostname + pid + 时间的哈希。
	h := fnv.New32a()
	hostname, _ := os.Hostname()
	_, _ = h.Write([]byte(hostname))
	_, _ = h.Write([]byte(strconv.Itoa(os.Getpid())))
	_, _ = h.Write([]byte(strconv.FormatInt(time.Now().UnixNano(), 10)))
	return uint16(h.Sum32()), nil
}
