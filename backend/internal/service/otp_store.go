package service

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

// auth_otp：验证码共享存储（SQLite）。多实例共库时可跨进程校验；发码用 UPSERT 占冷却窗防双发。

var otpStoreMu sync.Mutex

type storedOtp struct {
	Code      string
	ExpiresAt time.Time
	SentAt    time.Time
	Tries     int
}

func otpStoreKey(channel, purpose, target string) string {
	return strings.ToLower(strings.TrimSpace(channel)) + "|" +
		strings.ToLower(strings.TrimSpace(purpose)) + "|" +
		strings.TrimSpace(target)
}

// EnsureAuthOtpTable 启动时建表（存量库补建）。
func EnsureAuthOtpTable(ctx context.Context) {
	ddl := `CREATE TABLE IF NOT EXISTS auth_otp (
		OTP_KEY VARCHAR(160) PRIMARY KEY,
		CHANNEL VARCHAR(16) NOT NULL,
		PURPOSE VARCHAR(16) NOT NULL,
		TARGET VARCHAR(128) NOT NULL,
		CODE VARCHAR(16) NOT NULL,
		EXPIRES_AT DATETIME NOT NULL,
		SENT_AT DATETIME NOT NULL,
		TRIES INTEGER NOT NULL DEFAULT 0
	)`
	if _, err := g.DB().Exec(ctx, ddl); err != nil {
		g.Log().Warningf(ctx, "创建 auth_otp 表失败: %v", err)
		return
	}
	if _, err := g.DB().Exec(ctx, `CREATE INDEX IF NOT EXISTS idx_auth_otp_expires ON auth_otp(EXPIRES_AT)`); err != nil {
		g.Log().Warningf(ctx, "创建 idx_auth_otp_expires 失败: %v", err)
	}
}

func otpParseTime(raw string) time.Time {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}
	}
	for _, layout := range []string{
		"2006-01-02 15:04:05",
		time.RFC3339,
		"2006-01-02T15:04:05Z07:00",
	} {
		if t, err := time.ParseInLocation(layout, raw, time.Local); err == nil {
			return t
		}
	}
	return time.Time{}
}

func otpLoad(ctx context.Context, key string) (*storedOtp, error) {
	rec, err := g.DB().Model("auth_otp").Ctx(ctx).Where("OTP_KEY", key).One()
	if err != nil {
		return nil, err
	}
	if rec.IsEmpty() {
		return nil, nil
	}
	return &storedOtp{
		Code:      rec["CODE"].String(),
		ExpiresAt: otpParseTime(rec["EXPIRES_AT"].String()),
		SentAt:    otpParseTime(rec["SENT_AT"].String()),
		Tries:     rec["TRIES"].Int(),
	}, nil
}

// otpClaimSend 原子占发送窗：未过冷却返回剩余秒数；成功则写入占位 SENT_AT（CODE 暂空）。
func otpClaimSend(ctx context.Context, channel, purpose, target string, cooldown time.Duration) (waitSec int, err error) {
	otpStoreMu.Lock()
	defer otpStoreMu.Unlock()

	key := otpStoreKey(channel, purpose, target)
	now := time.Now()
	cutoff := now.Add(-cooldown)
	expires := now.Add(otpTTL)

	res, err := g.DB().Exec(ctx, `
INSERT INTO auth_otp(OTP_KEY, CHANNEL, PURPOSE, TARGET, CODE, EXPIRES_AT, SENT_AT, TRIES)
VALUES(?,?,?,?, '',?,?,0)
ON CONFLICT(OTP_KEY) DO UPDATE SET
  SENT_AT=excluded.SENT_AT,
  EXPIRES_AT=excluded.EXPIRES_AT,
  CODE='',
  TRIES=0
WHERE auth_otp.SENT_AT <= ?`,
		key, channel, purpose, target,
		expires.Format("2006-01-02 15:04:05"),
		now.Format("2006-01-02 15:04:05"),
		cutoff.Format("2006-01-02 15:04:05"),
	)
	if err != nil {
		return 0, fmt.Errorf("锁定验证码发送窗口失败: %w", err)
	}
	n, _ := res.RowsAffected()
	if n > 0 {
		return 0, nil
	}
	cur, loadErr := otpLoad(ctx, key)
	if loadErr != nil || cur == nil {
		return 1, nil
	}
	left := int(cooldown.Seconds()) - int(now.Sub(cur.SentAt).Seconds())
	if left < 1 {
		left = 1
	}
	return left, nil
}

func otpCommitCode(ctx context.Context, channel, purpose, target, code string) error {
	otpStoreMu.Lock()
	defer otpStoreMu.Unlock()
	key := otpStoreKey(channel, purpose, target)
	now := time.Now()
	_, err := g.DB().Exec(ctx, `
UPDATE auth_otp SET CODE=?, EXPIRES_AT=?, SENT_AT=?, TRIES=0 WHERE OTP_KEY=?`,
		code,
		now.Add(otpTTL).Format("2006-01-02 15:04:05"),
		now.Format("2006-01-02 15:04:05"),
		key,
	)
	return err
}

func otpAbortClaim(ctx context.Context, channel, purpose, target string) {
	otpStoreMu.Lock()
	defer otpStoreMu.Unlock()
	key := otpStoreKey(channel, purpose, target)
	cur, err := otpLoad(ctx, key)
	if err != nil || cur == nil {
		return
	}
	if strings.TrimSpace(cur.Code) == "" {
		_, _ = g.DB().Exec(ctx, `DELETE FROM auth_otp WHERE OTP_KEY=?`, key)
	}
}

func otpConsume(ctx context.Context, channel, purpose, target, code string) error {
	otpStoreMu.Lock()
	defer otpStoreMu.Unlock()

	key := otpStoreKey(channel, purpose, target)
	want := normalizeOtpCode(code)
	cur, err := otpLoad(ctx, key)
	if err != nil {
		return fmt.Errorf("read: %w", err)
	}
	if cur == nil || strings.TrimSpace(cur.Code) == "" || time.Now().After(cur.ExpiresAt) {
		_, _ = g.DB().Exec(ctx, `DELETE FROM auth_otp WHERE OTP_KEY=?`, key)
		return fmt.Errorf("expired")
	}
	cur.Tries++
	if cur.Tries > otpMaxTries {
		_, _ = g.DB().Exec(ctx, `DELETE FROM auth_otp WHERE OTP_KEY=?`, key)
		return fmt.Errorf("too_many")
	}
	if cur.Code != want {
		_, _ = g.DB().Exec(ctx, `UPDATE auth_otp SET TRIES=? WHERE OTP_KEY=?`, cur.Tries, key)
		return fmt.Errorf("mismatch")
	}
	_, _ = g.DB().Exec(ctx, `DELETE FROM auth_otp WHERE OTP_KEY=?`, key)
	return nil
}
