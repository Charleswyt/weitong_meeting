package service

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/os/gtime"

	v1 "cloud-conference-backend/api/v1"
	"cloud-conference-backend/internal/consts"
)

// BuildMeetingOverview 按维度聚合当前用户的全量会议概览数据，前端仅做渲染与兜底格式化。
// creatorNames 为本库发起人显示名（CreatorId → DisplayName）；缺省时极值卡退回 HostAccount。
func BuildMeetingOverview(
	items []ScheduleItem,
	userId int64,
	account string,
	dimension string,
	startDate string,
	endDate string,
	now time.Time,
	creatorNames map[int64]string,
) v1.MeetingOverviewRes {
	dim := normalizeOverviewDimension(dimension)
	winStart, winEnd := overviewTimeWindow(dim, startDate, endDate, now)
	nowUnix := now.Unix()

	res := v1.MeetingOverviewRes{
		Dimension: dim,
		Tags: v1.MeetingOverviewTagsVo{
			AccessModes: []v1.MeetingOverviewTagCountVo{},
			Categories:  []v1.MeetingOverviewTagCountVo{},
		},
	}

	var (
		earliestItem *v1.MeetingOverviewExtremeItemVo
		earliestTs   int64
		longestItem  *v1.MeetingOverviewExtremeItemVo
		longestSec   int64 = -1
		longestTs    int64
		latestItem   *v1.MeetingOverviewExtremeItemVo
		latestTs     int64

		edgeCount    int
		cloudCount   int
		meetingCount int
		voiceCount   int
		activeDays   = map[string]struct{}{}
		catCounts    = map[string]int{}
	)

	for _, it := range items {
		st := it.Status()
		if st == consts.MeetingStatusCancelled || st == consts.MeetingStatusFailed {
			continue
		}
		startUnix := overviewActualStart(it)
		endedAt := it.EndedAt()
		windowAnchor := startUnix
		if windowAnchor <= 0 {
			windowAnchor = it.StartAt()
		}
		if !inOverviewWindow(windowAnchor, winStart, winEnd) {
			continue
		}

		res.Volume.Total++

		isHost := isOverviewHost(it, userId, account)
		if isHost {
			res.Volume.Hosted++
		} else {
			res.Volume.Participated++
		}

		title := strings.TrimSpace(it.Title())
		if title == "" {
			title = "未命名会议"
		}

		switch classifyMeetingForm(title) {
		case "hybrid":
			res.Volume.Hybrid++
		case "offline":
			res.Volume.Offline++
		default:
			res.Volume.Online++
		}

		durSec := overviewDurationSec(it, startUnix, endedAt, nowUnix, st)
		res.Duration.TotalSeconds += durSec
		if isHost {
			res.Duration.HostedSeconds += durSec
		} else {
			res.Duration.ParticipatedSeconds += durSec
		}

		isVoice := isVoiceMeeting(it, title)
		if isVoice {
			res.Volume.Voice++
		} else if k := it.Kind(); k == "scheduled" || k == "interview" || k == "class" {
			res.Volume.Scheduled++
		} else {
			res.Volume.Quick++
		}
		if startUnix > 0 {
			activeDays[time.Unix(startUnix, 0).Format("2006-01-02")] = struct{}{}
		}
		if isVoice {
			voiceCount++
			res.DurationByKind.Voice.TotalSeconds += durSec
			if isHost {
				res.DurationByKind.Voice.HostedSeconds += durSec
			} else {
				res.DurationByKind.Voice.ParticipatedSeconds += durSec
			}
		} else {
			meetingCount++
			res.DurationByKind.Meeting.TotalSeconds += durSec
			if isHost {
				res.DurationByKind.Meeting.HostedSeconds += durSec
			} else {
				res.DurationByKind.Meeting.ParticipatedSeconds += durSec
			}
		}

		// 与录制页对齐：只统计已有可回放产物的场次，不用预约意愿位 CloudRecord。
		if it.HasReadyRecording() {
			res.Recording.Count++
			res.Duration.RecordingSeconds += durSec
			if isVoice {
				res.DurationByKind.Voice.RecordingSeconds += durSec
			} else {
				res.DurationByKind.Meeting.RecordingSeconds += durSec
			}
		}

		if startUnix > 0 {
			itemVo := buildExtremeVo(it, title, startUnix, durSec, creatorNames)
			if earliestItem == nil || startUnix < earliestTs {
				earliestTs = startUnix
				cp := itemVo
				earliestItem = &cp
			}
			// 「最近」按最近活跃时刻：已结束用结束时间，进行中用开始时间。
			activityTs := startUnix
			if endedAt != nil && endedAt.Timestamp() > activityTs {
				activityTs = endedAt.Timestamp()
			}
			if latestItem == nil || activityTs > latestTs {
				latestTs = activityTs
				cp := itemVo
				latestItem = &cp
			}
			if durSec > longestSec || (durSec == longestSec && startUnix > longestTs) {
				longestSec = durSec
				longestTs = startUnix
				cp := itemVo
				longestItem = &cp
			}
		}

		if isEdgeAccessTitle(title) {
			edgeCount++
		} else {
			cloudCount++
		}
		cat := classifyMeetingCategory(title)
		catCounts[cat]++
	}

	res.Volume.ActiveDays = len(activeDays)
	if res.Volume.Total > 0 {
		res.Duration.AverageSeconds = int64(math.Round(float64(res.Duration.TotalSeconds) / float64(res.Volume.Total)))
		res.Recording.CoverageRate = math.Round(float64(res.Recording.Count)*1000/float64(res.Volume.Total)) / 10
	}
	if meetingCount > 0 {
		res.DurationByKind.Meeting.AverageSeconds = int64(math.Round(float64(res.DurationByKind.Meeting.TotalSeconds) / float64(meetingCount)))
	}
	if voiceCount > 0 {
		res.DurationByKind.Voice.AverageSeconds = int64(math.Round(float64(res.DurationByKind.Voice.TotalSeconds) / float64(voiceCount)))
	}

	res.Extremes = v1.MeetingOverviewExtremesVo{
		Earliest: earliestItem,
		Longest:  longestItem,
		Latest:   latestItem,
	}

	res.Tags.AccessModes = []v1.MeetingOverviewTagCountVo{
		{Key: "edge", Label: "边缘入会", Count: edgeCount},
		{Key: "cloud", Label: "云端入会", Count: cloudCount},
	}

	cats := make([]v1.MeetingOverviewTagCountVo, 0, len(catCounts))
	for label, cnt := range catCounts {
		if cnt <= 0 {
			continue
		}
		cats = append(cats, v1.MeetingOverviewTagCountVo{
			Key:   label,
			Label: label,
			Count: cnt,
		})
	}
	sort.Slice(cats, func(i, j int) bool {
		if cats[i].Count != cats[j].Count {
			return cats[i].Count > cats[j].Count
		}
		return cats[i].Label < cats[j].Label
	})
	res.Tags.Categories = cats

	return res
}

func normalizeOverviewDimension(dim string) string {
	switch strings.ToLower(strings.TrimSpace(dim)) {
	case "month", "week", "custom":
		return strings.ToLower(strings.TrimSpace(dim))
	default:
		return "total"
	}
}

func overviewTimeWindow(dim, startDate, endDate string, now time.Time) (int64, int64) {
	loc := now.Location()
	switch dim {
	case "month":
		start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
		end := start.AddDate(0, 1, 0).Add(-time.Second)
		return start.Unix(), end.Unix()
	case "week":
		wd := int(now.Weekday())
		if wd == 0 {
			wd = 7
		}
		start := time.Date(now.Year(), now.Month(), now.Day()-(wd-1), 0, 0, 0, 0, loc)
		end := start.AddDate(0, 0, 7).Add(-time.Second)
		return start.Unix(), end.Unix()
	case "custom":
		var sUnix, eUnix int64
		if t, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(startDate), loc); err == nil {
			sUnix = t.Unix()
		}
		if t, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(endDate), loc); err == nil {
			eUnix = t.Add(24*time.Hour - time.Second).Unix()
		}
		return sUnix, eUnix
	default:
		return 0, 0
	}
}

func inOverviewWindow(ts, start, end int64) bool {
	if start == 0 && end == 0 {
		return true
	}
	if ts <= 0 {
		return false
	}
	if start > 0 && ts < start {
		return false
	}
	if end > 0 && ts > end {
		return false
	}
	return true
}

func isOverviewHost(it ScheduleItem, userId int64, account string) bool {
	if it.Local != nil && it.Local.CreatorId == userId {
		return true
	}
	if account != "" && strings.EqualFold(strings.TrimSpace(it.HostAccount()), strings.TrimSpace(account)) {
		return true
	}
	return false
}

func overviewActualStart(it ScheduleItem) int64 {
	if it.Local != nil && it.Local.StartedAt != nil {
		return it.Local.StartedAt.Timestamp()
	}
	return it.StartAt()
}

func overviewDurationSec(it ScheduleItem, startUnix int64, endedAt *gtime.Time, nowUnix int64, status string) int64 {
	if endedAt != nil && startUnix > 0 && endedAt.Timestamp() >= startUnix {
		return endedAt.Timestamp() - startUnix
	}
	if status == consts.MeetingStatusRunning && startUnix > 0 && nowUnix > startUnix {
		return nowUnix - startUnix
	}
	// 已结束但缺结束戳时，勿用预约时长冒充「实际时长」拉高最长/最近。
	if status == consts.MeetingStatusEnded {
		mins := it.EffectiveDurationMin()
		if mins > 0 {
			return int64(mins) * 60
		}
		return 0
	}
	mins := it.DurationMin()
	if mins < 0 {
		mins = 0
	}
	return int64(mins) * 60
}

func buildExtremeVo(
	it ScheduleItem,
	title string,
	startUnix, durSec int64,
	creatorNames map[int64]string,
) v1.MeetingOverviewExtremeItemVo {
	var id int64
	if it.Local != nil {
		id = it.Local.Id
	} else {
		id = it.RoomKey
	}
	st := time.Unix(startUnix, 0)
	endTime := st.Add(time.Duration(durSec) * time.Second).Format("15:04")
	if it.Status() == consts.MeetingStatusEnded {
		endTime = ""
		if t := it.EndedAt(); t != nil {
			endTime = time.Unix(t.Timestamp(), 0).Format("15:04")
		}
	}
	hostName := ""
	if it.Local != nil && creatorNames != nil {
		hostName = strings.TrimSpace(creatorNames[it.Local.CreatorId])
	}
	if hostName == "" {
		rawHost := strings.TrimSpace(it.HostAccount())
		// urn:weitong:{userId} → 尽量解析成显示名，绝不把 URN 甩给前端。
		if idStr, ok := strings.CutPrefix(rawHost, "urn:weitong:"); ok {
			if uid, err := strconv.ParseInt(idStr, 10, 64); err == nil && creatorNames != nil {
				hostName = strings.TrimSpace(creatorNames[uid])
			}
			if hostName == "" && it.Local != nil && creatorNames != nil {
				hostName = strings.TrimSpace(creatorNames[it.Local.CreatorId])
			}
			if hostName == "" {
				hostName = "主持人"
			}
		} else {
			hostName = rawHost
		}
	}
	return v1.MeetingOverviewExtremeItemVo{
		Id:              id,
		Title:           title,
		HostName:        hostName,
		MeetingNo:       it.Number(),
		StartTime:       st.Format("2006-01-02 15:04"),
		EndTime:         endTime,
		DurationSeconds: durSec,
	}
}

func classifyMeetingForm(title string) string {
	t := strings.ToLower(title)
	if containsAny(t, "线上线下", "融合", "混合", "联动", "会场+线上") {
		return "hybrid"
	}
	if containsAny(t, "线下", "现场会", "实地", "座谈") && !containsAny(t, "线上", "视频", "远程") {
		return "offline"
	}
	return "online"
}

func isVoiceMeeting(it ScheduleItem, title string) bool {
	if it.Kind() == "voice" {
		return true
	}
	return containsAny(strings.ToLower(title), "语音", "对讲", "音频通话")
}

func isEdgeAccessTitle(title string) bool {
	t := strings.ToLower(title)
	return containsAny(t, "边缘", "边端", "卫星", "卫通", "板卡", "车载", "便携", "前指", "外场", "edge")
}

func classifyMeetingCategory(title string) string {
	t := strings.ToLower(title)
	switch {
	case containsAny(t, "评审", "验收", "立项", "复盘"):
		return "评审会"
	case containsAny(t, "保障", "值守", "应急", "演练", "巡检"):
		return "保障会"
	case containsAny(t, "调试", "联调", "对接", "排查", "测试", "排障"):
		return "调试对接"
	case containsAny(t, "技术", "交流", "研讨", "方案", "架构", "培训", "宣贯"):
		return "技术交流"
	case containsAny(t, "例会", "周会", "晨会", "月会", "同步", "汇报"):
		return "例会同步"
	default:
		return "日常会议"
	}
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
