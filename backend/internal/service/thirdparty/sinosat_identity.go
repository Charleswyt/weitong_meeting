package thirdparty

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// The two services run on the same cloud host. The credential is never sent through public ingress.
func exchangeSinosatIdentity(ctx context.Context, endpoint string, id int64, username, displayName string) (*AuthResult, error) {
	payload, err := json.Marshal(map[string]interface{}{"id": id, "username": username, "displayName": displayName})
	if err != nil {
		return nil, err
	}
	res, err := sinosatBridgeRequest(ctx, endpoint, http.MethodPost, "/zwt-meeting/api/v1/session/weitong", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	var body struct {
		Token     string
		Username  string
		ExpiresIn int64
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 16384)).Decode(&body); err != nil || body.Token == "" {
		return nil, fmt.Errorf("媒体身份响应无效")
	}
	return &AuthResult{OK: true, Token: body.Token, Username: body.Username, ExpiresAt: body.ExpiresIn}, nil
}

func sinosatBridgeRequest(ctx context.Context, endpoint, method, path string, body io.Reader) (*http.Response, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "http" || !net.ParseIP(u.Hostname()).IsLoopback() || u.User != nil ||
		u.RawQuery != "" || u.Fragment != "" || u.Path != "/zwt-meeting/api/v1/session/weitong" {
		return nil, fmt.Errorf("会议身份交换地址需要使用本机回环接口")
	}
	secret, err := os.ReadFile(os.Getenv("WEITONG_MEDIA_TOKEN_FILE"))
	if err != nil || len(strings.TrimSpace(string(secret))) < 32 {
		return nil, fmt.Errorf("未配置会议身份交换凭据")
	}
	u.Path = path
	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(string(secret)))
	client := &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, fmt.Errorf("会议媒体接口返回 HTTP %d", res.StatusCode)
	}
	return res, nil
}

func sinosatRoomEmpty(ctx context.Context, number string) bool {
	res, err := sinosatBridgeRequest(ctx, os.Getenv("WEITONG_MEDIA_EXCHANGE_URL"), http.MethodGet, "/internal/weitong/activity", nil)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	var activity struct {
		SampledAt float64
		Rooms     map[string]struct{ Members, Tracks []json.RawMessage }
	}
	if json.NewDecoder(io.LimitReader(res.Body, 2<<20)).Decode(&activity) != nil || activity.Rooms == nil {
		return false
	}
	age := time.Since(time.Unix(int64(activity.SampledAt), 0))
	if age < -time.Second || age > 15*time.Second {
		return false
	}
	room, found := activity.Rooms[number]
	return !found || (room.Members != nil && room.Tracks != nil && len(room.Members) == 0 && len(room.Tracks) == 0)
}
