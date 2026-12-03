package service

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/url"
	"path"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gogf/gf/v2/frame/g"

	"cloud-conference-backend/internal/errs"
)

const (
	chatFileMaxBytes   = 8 << 20
	chatVoiceMaxBytes  = 2 << 20
	chatFileRetention  = 7 * 24 * time.Hour
	chatFilePathFormat = "/api/v1/chat/files/%d"
)

// ChatFile 一份会中附件或语音的字节与归属。聊天正文只带短路径。
type ChatFile struct {
	MeetingId int64
	UserId    int64
	Name      string
	Mime      string
	Kind      string
	Data      []byte
}

// SaveChatFile 落库并返回读取路径。kind 只接受 file 或 voice。
func SaveChatFile(ctx context.Context, meetingId, userId int64, name, kind string, content io.Reader) (string, error) {
	limit := chatFileMaxBytes
	if kind == "voice" {
		limit = chatVoiceMaxBytes
	} else if kind != "file" {
		return "", errs.Bizf("不支持的附件类型")
	}
	data, err := io.ReadAll(io.LimitReader(content, int64(limit)+1))
	if err != nil {
		return "", fmt.Errorf("读取附件失败: %w", err)
	}
	if len(data) == 0 {
		return "", errs.Bizf("文件是空的")
	}
	if len(data) > limit {
		return "", errs.Bizf("文件超过 %d MB 上限", limit>>20)
	}
	safeName, mime, ok := classifyChatFile(name, kind, data)
	if !ok {
		if kind == "voice" {
			return "", errs.Bizf("只支持浏览器录制的语音")
		}
		return "", errs.Bizf("这种文件不能发到聊天里")
	}
	id, err := g.DB().Model("chat_file").Ctx(ctx).Data(g.Map{
		"MEETING_ID": meetingId,
		"USER_ID":    userId,
		"NAME":       safeName,
		"MIME":       mime,
		"KIND":       kind,
		"DATA":       data,
		"CREATED_AT": time.Now().Format("2006-01-02 15:04:05"),
	}).InsertAndGetId()
	if err != nil {
		return "", fmt.Errorf("保存附件失败: %w", err)
	}
	return fmt.Sprintf(chatFilePathFormat, id), nil
}

// LoadChatFile 读一份附件；不存在或类型不可信时返回 nil。
func LoadChatFile(ctx context.Context, id int64) (*ChatFile, error) {
	if id <= 0 {
		return nil, nil
	}
	rec, err := g.DB().Model("chat_file").Ctx(ctx).
		Fields("MEETING_ID", "USER_ID", "NAME", "MIME", "KIND", "DATA").
		Where("ID", id).One()
	if err != nil {
		return nil, fmt.Errorf("查询附件失败: %w", err)
	}
	if rec.IsEmpty() {
		return nil, nil
	}
	kind := rec["KIND"].String()
	mime := rec["MIME"].String()
	if !allowedChatFileMime(kind, mime) {
		return nil, nil
	}
	return &ChatFile{
		MeetingId: rec["MEETING_ID"].Int64(),
		UserId:    rec["USER_ID"].Int64(),
		Name:      rec["NAME"].String(),
		Mime:      mime,
		Kind:      kind,
		Data:      rec["DATA"].Bytes(),
	}, nil
}

// CleanupExpiredChatFiles 删除超过保留期的会中附件，返回删除条数。
func CleanupExpiredChatFiles(ctx context.Context) (int64, error) {
	cutoff := time.Now().Add(-chatFileRetention).Format("2006-01-02 15:04:05")
	res, err := g.DB().Exec(ctx, `DELETE FROM chat_file WHERE CREATED_AT < ?`, cutoff)
	if err != nil {
		return 0, fmt.Errorf("清理聊天附件失败: %w", err)
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// ContentDisposition 语音给播放器内联，其余一律当下载，避免浏览器把文档当页面打开。
func ContentDisposition(kind, name string) string {
	disp := "attachment"
	if kind == "voice" {
		disp = "inline"
	}
	fallback := "file"
	var ascii strings.Builder
	for _, r := range name {
		if r > 31 && r < 127 && r != '"' && r != '\\' {
			ascii.WriteRune(r)
		}
	}
	if ascii.Len() > 0 {
		fallback = ascii.String()
	}
	return fmt.Sprintf(`%s; filename="%s"; filename*=UTF-8''%s`, disp, fallback, url.PathEscape(name))
}

func classifyChatFile(name, kind string, data []byte) (safeName, mime string, ok bool) {
	if looksDangerous(data) {
		return "", "", false
	}
	if kind == "voice" {
		mime, ok = sniffVoiceMime(data)
		return "voice", mime, ok
	}
	ext := strings.ToLower(path.Ext(cleanChatFileName(name)))
	mime, ok = fileExtMime[ext]
	if !ok {
		return "", "", false
	}
	return cleanChatFileName(name), mime, true
}

func cleanChatFileName(name string) string {
	name = path.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.Map(func(r rune) rune {
		if r == '\t' || r == '\r' || r == '\n' || r < 32 {
			return ' '
		}
		return r
	}, name)
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." {
		return "附件"
	}
	if utf8.RuneCountInString(name) > 80 {
		rs := []rune(name)
		name = string(rs[:80])
	}
	return name
}

func looksDangerous(data []byte) bool {
	head := bytes.TrimSpace(data)
	if len(head) >= 2 && head[0] == 'M' && head[1] == 'Z' {
		return true
	}
	if len(head) >= 4 && head[0] == 0x7f && head[1] == 'E' && head[2] == 'L' && head[3] == 'F' {
		return true
	}
	low := strings.ToLower(string(head[:min(64, len(head))]))
	return strings.HasPrefix(low, "<html") || strings.HasPrefix(low, "<!doctype") ||
		strings.HasPrefix(low, "<svg") || strings.HasPrefix(low, "<script") ||
		strings.HasPrefix(low, "<?php")
}

func sniffVoiceMime(data []byte) (string, bool) {
	if len(data) >= 4 && data[0] == 0x1a && data[1] == 0x45 && data[2] == 0xdf && data[3] == 0xa3 {
		return "audio/webm", true
	}
	if len(data) >= 4 && string(data[:4]) == "OggS" {
		return "audio/ogg", true
	}
	if len(data) >= 12 && string(data[4:8]) == "ftyp" {
		return "audio/mp4", true
	}
	if len(data) >= 3 && string(data[:3]) == "ID3" {
		return "audio/mpeg", true
	}
	if len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WAVE" {
		return "audio/wav", true
	}
	return "", false
}

var fileExtMime = map[string]string{
	".pdf":  "application/pdf",
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".webp": "image/webp",
	".gif":  "image/gif",
	".txt":  "text/plain; charset=utf-8",
	".csv":  "text/csv; charset=utf-8",
	".zip":  "application/zip",
	".doc":  "application/msword",
	".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	".xls":  "application/vnd.ms-excel",
	".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	".ppt":  "application/vnd.ms-powerpoint",
	".pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
}

func allowedChatFileMime(kind, mime string) bool {
	if kind == "voice" {
		switch mime {
		case "audio/webm", "audio/ogg", "audio/mp4", "audio/mpeg", "audio/wav":
			return true
		default:
			return false
		}
	}
	if kind != "file" {
		return false
	}
	for _, allowed := range fileExtMime {
		if mime == allowed {
			return true
		}
	}
	return false
}
