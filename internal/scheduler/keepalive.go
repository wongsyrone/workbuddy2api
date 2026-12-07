package scheduler

import (
	"time"

	"workbuddy2api/internal/auth"
)

const (
	keepaliveRefreshWindow    = 72 * time.Hour
	keepaliveMaxRefreshAge    = 14 * 24 * time.Hour
	keepaliveUnknownExpiryGap = 24 * time.Hour
)

// 凭证文件写回时间近似最近一次续期时间，复用状态接口的同一来源。
func keepaliveRefreshDue(a *auth.Auth, now time.Time) bool {
	if a == nil {
		return false
	}
	expiry := a.ExpiresAtValue()
	last, hasLast := a.CredWrittenAt()
	if expiry <= 0 {
		return !hasLast || now.Sub(last) >= keepaliveUnknownExpiryGap
	}
	if time.Unix(expiry, 0).Sub(now) <= keepaliveRefreshWindow {
		return true
	}
	return hasLast && now.Sub(last) >= keepaliveMaxRefreshAge
}
