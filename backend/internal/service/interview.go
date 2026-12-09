package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"time"
	"unicode"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/mozillazg/go-pinyin"

	v1 "cloud-conference-backend/api/v1"
	"cloud-conference-backend/internal/consts"
	"cloud-conference-backend/internal/dao"
	"cloud-conference-backend/internal/errs"
	"cloud-conference-backend/internal/model/do"
	"cloud-conference-backend/internal/model/entity"
	"cloud-conference-backend/internal/password"
)

const (
	maxConcurrentInterviewCandidates = 1
	maxInterviewCandidatesPerRoom    = 50

	// interviewUserIdBase 面试账号身份不落 sys_user，用这一段保留 id 签发令牌、写受邀名单，
	// 与 sys_user 自增主键永不相交。
	interviewUserIdBase int64 = 9_000_000_000_000
)

// 面试入会会话态（与 USED_JOINS 配额拆开）：
// 0=需进等候室；1=已点名放行、尚未成功入会计次；2=本轮已计次，异常退出可重进。
const (
	interviewJoinSessionNone     = 0
	interviewJoinSessionAdmitted = 1
	interviewJoinSessionActive   = 2
)

type interviewAccountRow struct {
	Id             int64       `orm:"ID"`
	AppointmentId  int64       `orm:"APPOINTMENT_ID"`
	MeetingNumber  string      `orm:"MEETING_NUMBER"`
	UserId         int64       `orm:"USER_ID"`
	CandidateName  string      `orm:"CANDIDATE_NAME"`
	Username       string      `orm:"USERNAME"`
	Password       string      `orm:"PASSWORD"`
	MaxJoins       int         `orm:"MAX_JOINS"`
	UsedJoins      int         `orm:"USED_JOINS"`
	JoinSession    int         `orm:"JOIN_SESSION"`
	SlotMinutes    int         `orm:"SLOT_MINUTES"`
	OvertimePolicy string      `orm:"OVERTIME_POLICY"`
	SlotStartedAt  *gtime.Time `orm:"SLOT_STARTED_AT"`
	QueueOrder     int         `orm:"QUEUE_ORDER"`
	ExpiresAt      *gtime.Time `orm:"EXPIRES_AT"`
}

const (
	InterviewOvertimeRemind = "remind"
	InterviewOvertimeForce  = "force"
)

func normalizeInterviewOvertimePolicy(raw string) string {
	if strings.EqualFold(strings.TrimSpace(raw), InterviewOvertimeForce) {
		return InterviewOvertimeForce
	}
	return InterviewOvertimeRemind
}

func normalizeInterviewSlotMinutes(n int) int {
	if n < 1 {
		return 20
	}
	if n > 240 {
		return 240
	}
	return n
}

// IsInterviewUserId 判断令牌里的 userId 是否属于面试账号身份段。
func IsInterviewUserId(id int64) bool {
	return id >= interviewUserIdBase
}

// CreateInterviewRoom 创建会议，并为每位面试者在 interview_account 中生成独立的临时登录账号与口令。
func (s *MeetingService) CreateInterviewRoom(
	ctx context.Context,
	creatorId int64,
	hostAccount string,
	req *v1.InterviewCreateReq,
) (*v1.InterviewCreateRes, error) {
	candidates := cleanCandidateNames(req.Candidates)
	if len(candidates) == 0 {
		return nil, errs.Bizf("请至少填写一位面试者姓名")
	}
	if len(candidates) > maxInterviewCandidatesPerRoom {
		return nil, errs.Bizf("单次最多创建 %d 位面试者账号", maxInterviewCandidatesPerRoom)
	}

	expiresGT, err := gtime.StrToTime(strings.TrimSpace(req.ExpiresAt))
	if err != nil || expiresGT == nil {
		return nil, errs.Bizf("账号有效期格式不正确")
	}
	if !expiresGT.Time.After(time.Now()) {
		return nil, errs.Bizf("账号有效期必须晚于当前时间")
	}
	startGT, err := gtime.StrToTime(strings.TrimSpace(req.StartTime))
	if err != nil || startGT == nil {
		return nil, errs.Bizf("开始时间格式不正确")
	}

	maxJoins := req.MaxJoins
	if maxJoins <= 0 {
		maxJoins = 1
	}
	defaultSlot := normalizeInterviewSlotMinutes(req.SlotMinutes)
	overtimePolicy := normalizeInterviewOvertimePolicy(req.OvertimePolicy)
	slotMins := make([]int, len(candidates))
	totalSlot := 0
	for i := range candidates {
		slotMin := defaultSlot
		if i < len(req.CandidateSlotMinutes) && req.CandidateSlotMinutes[i] > 0 {
			slotMin = normalizeInterviewSlotMinutes(req.CandidateSlotMinutes[i])
		}
		slotMins[i] = slotMin
		totalSlot += slotMin
	}
	if totalSlot < 1 {
		totalSlot = defaultSlot
	}
	// 整场预计时长由每人面试时长合计，不再单独手填。
	durMin := totalSlot
	meetingEnd := startGT.Time.Add(time.Duration(durMin) * time.Minute)
	if expiresGT.Time.Before(meetingEnd) {
		return nil, errs.Bizf("账号有效期不能早于面试结束时间")
	}

	m, syncReason, err := s.Schedule(ctx, creatorId, &ScheduleInput{
		Title:           strings.TrimSpace(req.Title),
		StartTime:       strings.TrimSpace(req.StartTime),
		DurationMinutes: durMin,
		CloudRecord:     req.CloudRecord,
		AllowWaiting:    true,
		HostAccount:     hostAccount,
		LaunchKind:      "interview",
	})
	if err != nil {
		return nil, err
	}

	accounts := make([]v1.InterviewAccountVo, 0, len(candidates))
	participantIds := make([]int64, 0, len(candidates))
	reserved := make(map[string]bool, len(candidates))

	for i, name := range candidates {
		username, err := generateUniqueInterviewUsername(ctx, name, reserved)
		if err != nil {
			return nil, fmt.Errorf("生成面试者账号失败: %w", err)
		}
		reserved[username] = true
		plainPass := readableInterviewPassword()
		hashed, err := password.Hash(plainPass)
		if err != nil {
			return nil, fmt.Errorf("加密面试者密码失败: %w", err)
		}

		slotMin := slotMins[i]

		// USER_ID 列唯一，先写一个不会冲突的负数占位，拿到自增 ID 后再换成身份段 id。
		rowId, err := g.DB().Model("interview_account").Ctx(ctx).Data(g.Map{
			"APPOINTMENT_ID":  m.Id,
			"MEETING_NUMBER":  m.ThirdPartyMeetingNumber,
			"USER_ID":         -(time.Now().UnixNano() + int64(i)),
			"CANDIDATE_NAME":  name,
			"USERNAME":        username,
			"PASSWORD":        hashed,
			"MAX_JOINS":       maxJoins,
			"USED_JOINS":      0,
			"JOIN_SESSION":    interviewJoinSessionNone,
			"SLOT_MINUTES":    slotMin,
			"OVERTIME_POLICY": overtimePolicy,
			"QUEUE_ORDER":     i + 1,
			"EXPIRES_AT":      expiresGT.Format("Y-m-d H:i:s"),
			"CREATED_BY":      creatorId,
		}).InsertAndGetId()
		if err != nil {
			return nil, fmt.Errorf("写入面试账号失败: %w", err)
		}
		userId := interviewUserIdBase + rowId
		if _, err := g.DB().Model("interview_account").Ctx(ctx).
			Where("ID", rowId).Data(g.Map{"USER_ID": userId}).Update(); err != nil {
			return nil, fmt.Errorf("写入面试账号身份失败: %w", err)
		}

		participantIds = append(participantIds, userId)
		accounts = append(accounts, v1.InterviewAccountVo{
			CandidateName:  name,
			Username:       username,
			Password:       plainPass,
			MaxJoins:       maxJoins,
			SlotMinutes:    slotMin,
			OvertimePolicy: overtimePolicy,
			ExpiresAt:      expiresGT.Format("Y-m-d H:i"),
		})
	}

	if len(participantIds) > 0 {
		if err := PersistInvitees(ctx, m.Id, participantIds); err != nil {
			glog.Warningf(ctx, "面试工坊 %d 写入受邀名单失败: %v", m.Id, err)
		}
		clearScheduleCache()
	}

	startStr := req.StartTime
	if m.StartTime != nil {
		startStr = m.StartTime.Format("Y-m-d H:i")
	}

	return &v1.InterviewCreateRes{
		MeetingId:       m.Id,
		MeetingNo:       m.ThirdPartyMeetingNumber,
		Title:           m.Title,
		StartTime:       startStr,
		DurationMinutes: m.DurationMinutes,
		SyncReason:      syncReason,
		Accounts:        accounts,
	}, nil
}

// loginInterviewAccount 口令登录在 sys_user 查无此人时的第二站：只认 interview_account。
// 返回 (nil, nil) 表示也不是面试账号，由调用方统一回「用户名或密码错误」。
func loginInterviewAccount(ctx context.Context, username, plainPass string) (*entity.SysUser, error) {
	row, err := findInterviewAccount(ctx, "USERNAME", username)
	if err != nil || row == nil || row.Password == "" {
		return nil, err
	}
	if !password.Verify(row.Password, plainPass) {
		return nil, nil
	}
	if isInterviewAccountExpired(row, time.Now()) {
		return nil, errs.Bizf("当前账户已经过期")
	}
	return interviewRowToUser(row), nil
}

// loadInterviewUser 按身份段 id 取面试账号，并按 SysUser 形状交给 GetMe / 三方令牌等调用方。
func loadInterviewUser(ctx context.Context, userId int64) (*entity.SysUser, error) {
	row, err := findInterviewAccount(ctx, "USER_ID", userId)
	if err != nil {
		return nil, fmt.Errorf("查询面试账号失败: %w", err)
	}
	if row == nil {
		return nil, errs.Bizf("当前账户已经过期")
	}
	return interviewRowToUser(row), nil
}

func interviewRowToUser(row *interviewAccountRow) *entity.SysUser {
	return &entity.SysUser{
		Id:          row.UserId,
		Username:    row.Username,
		DisplayName: row.CandidateName,
		AccountType: consts.AccountTypeTempUser,
		Status:      1,
	}
}

// loadInterviewInvitees 面试者不在 sys_user，受邀名单要从 interview_account 补齐。
func loadInterviewInvitees(ctx context.Context, appointmentId int64) []Invitee {
	var rows []interviewAccountRow
	if err := g.DB().Model("interview_account").Ctx(ctx).
		Where("APPOINTMENT_ID", appointmentId).
		WhereGTE("USER_ID", interviewUserIdBase).
		OrderAsc("ID").
		Scan(&rows); err != nil {
		glog.Warningf(ctx, "查询面试工坊 %d 受邀面试者失败: %v", appointmentId, err)
		return nil
	}
	out := make([]Invitee, 0, len(rows))
	for _, r := range rows {
		out = append(out, Invitee{UserId: r.UserId, Name: r.CandidateName})
	}
	return out
}

// CheckInterviewAccountLogin 登录时校验面试临时账号：只卡过期。
// 开会次数在「主持人点名放行」时扣；异常退出后还要能重新登录进指定会议室。
func CheckInterviewAccountLogin(ctx context.Context, userId int64) error {
	row, err := findInterviewAccount(ctx, "USER_ID", userId)
	if err != nil || row == nil {
		return nil
	}
	if row.ExpiresAt != nil && time.Now().After(row.ExpiresAt.Time) {
		return errs.Bizf("当前账户已经过期")
	}
	return nil
}

// InterviewAccountProfile 登录/GetMe 给前端的面试账号绑定信息。
type InterviewAccountProfile struct {
	MeetingNo     string
	AppointmentId int64
	MaxJoins      int
	UsedJoins     int
}

// LoadInterviewAccountProfile 非面试账号返回 nil。
func LoadInterviewAccountProfile(ctx context.Context, userId int64) *InterviewAccountProfile {
	if !IsInterviewUserId(userId) {
		return nil
	}
	row, err := findInterviewAccount(ctx, "USER_ID", userId)
	if err != nil || row == nil {
		return nil
	}
	no := strings.TrimSpace(row.MeetingNumber)
	if no == "" && row.AppointmentId > 0 {
		m, err := NewMeetingService(nil).GetDetail(ctx, row.AppointmentId)
		if err == nil && m != nil {
			no = strings.TrimSpace(m.ThirdPartyMeetingNumber)
		}
	}
	return &InterviewAccountProfile{
		MeetingNo:     no,
		AppointmentId: row.AppointmentId,
		MaxJoins:      row.MaxJoins,
		UsedJoins:     row.UsedJoins,
	}
}

// EnsureInterviewMeetingBound 面试账号只能进自己绑定的那一场；其余会议号一律拒绝。
func EnsureInterviewMeetingBound(ctx context.Context, userId int64, local *entity.MeetingAppointment, externalNo string) error {
	if !IsInterviewUserId(userId) {
		return nil
	}
	row, err := findInterviewAccount(ctx, "USER_ID", userId)
	if err != nil || row == nil {
		return errs.Bizf("当前账户已经过期")
	}
	wantNo := strings.TrimSpace(row.MeetingNumber)
	gotNo := strings.TrimSpace(externalNo)
	if wantNo != "" && gotNo != "" && wantNo != gotNo {
		return errs.Bizf("该面试账号只能进入会议 %s", wantNo)
	}
	if local != nil && row.AppointmentId > 0 && local.Id != row.AppointmentId {
		return errs.Bizf("该面试账号只能进入指定的面试会议室")
	}
	if wantNo == "" && row.AppointmentId > 0 && local == nil {
		return errs.Bizf("该面试账号只能进入指定的面试会议室")
	}
	return nil
}

// InterviewMayReenter 本轮已放行或已进会（JOIN_SESSION≥1）且会议未终态：异常退出可跳过等候室重进。
func InterviewMayReenter(ctx context.Context, userId, appointmentId int64, meetingStatus string) bool {
	if !IsInterviewUserId(userId) || appointmentId <= 0 {
		return false
	}
	if IsTerminalStatus(meetingStatus) {
		return false
	}
	row, err := findInterviewAccount(ctx, "USER_ID", userId)
	if err != nil || row == nil {
		return false
	}
	if row.AppointmentId != appointmentId {
		return false
	}
	return row.JoinSession >= interviewJoinSessionAdmitted
}

// InterviewLobbyBlocked 无本轮放行态且配额已用完：不能再进等候室。
// 开启下一轮前需主持人先拒绝/清场，把 JOIN_SESSION 清回 0，再点名放行。
func InterviewLobbyBlocked(ctx context.Context, userId int64) error {
	if !IsInterviewUserId(userId) {
		return nil
	}
	row, err := findInterviewAccount(ctx, "USER_ID", userId)
	if err != nil || row == nil {
		return nil
	}
	if row.JoinSession >= interviewJoinSessionAdmitted {
		return nil
	}
	if row.MaxJoins > 0 && row.UsedJoins >= row.MaxJoins {
		return errs.Bizf("可开会次数已用完")
	}
	return nil
}

// CheckInterviewJoinGuard 入会时校验：
// 1. 截止时间；
// 2. 同一场面试中，同时在线的面试者不能超过 maxConcurrentInterviewCandidates。
func CheckInterviewJoinGuard(ctx context.Context, userId, appointmentId int64, onlineUserIds []int64) error {
	row, err := findInterviewAccount(ctx, "USER_ID", userId)
	if err != nil || row == nil {
		return nil
	}
	if row.ExpiresAt != nil && time.Now().After(row.ExpiresAt.Time) {
		return errs.Bizf("当前账户已经过期")
	}

	targetApptId := row.AppointmentId
	if appointmentId > 0 && row.AppointmentId > 0 && appointmentId == row.AppointmentId {
		targetApptId = appointmentId
	}
	if targetApptId <= 0 {
		return nil
	}

	var peers []interviewAccountRow
	if err := g.DB().Model("interview_account").Ctx(ctx).
		Fields("USER_ID").
		Where("APPOINTMENT_ID", targetApptId).
		Scan(&peers); err != nil {
		glog.Warningf(ctx, "查询面试工坊 %d 同场账号失败: %v", targetApptId, err)
		return nil
	}

	peerSet := make(map[int64]bool, len(peers))
	for _, p := range peers {
		peerSet[p.UserId] = true
	}

	activeOtherCandidates := make(map[int64]bool)
	for _, uid := range onlineUserIds {
		if uid == userId {
			continue
		}
		if peerSet[uid] {
			activeOtherCandidates[uid] = true
		}
	}
	if len(activeOtherCandidates) >= maxConcurrentInterviewCandidates {
		return errs.Bizf("当前面试工坊同时进入的面试者不能超过 %d 人，请稍后再试", maxConcurrentInterviewCandidates)
	}
	return nil
}

// SyncInterviewAccountExpiry 预约改期后：把该场面试账号有效期抬到「会议结束」之后，
// 避免改了开始时间/时长，候选人仍按旧截止时间无法登录。
// 只抬高、不缩短：已发放账号的原截止若更晚则保留。
func SyncInterviewAccountExpiry(ctx context.Context, appointmentId int64, start *gtime.Time, durationMinutes int) {
	if appointmentId <= 0 || start == nil {
		return
	}
	mins := durationMinutes
	if mins < 1 {
		mins = 60
	}
	// 会议结束后再留 2 小时缓冲，方便拖堂/迟到登录取证。
	meetingEnd := start.Time.Add(time.Duration(mins)*time.Minute + 2*time.Hour)
	expires := meetingEnd.Format("2006-01-02 15:04:05")
	res, err := g.DB().Exec(ctx,
		`UPDATE interview_account
SET EXPIRES_AT = ?
WHERE APPOINTMENT_ID = ?
  AND EXPIRES_AT < ?`,
		expires, appointmentId, expires,
	)
	if err != nil {
		glog.Warningf(ctx, "同步面试账号有效期失败 appointment=%d: %v", appointmentId, err)
		return
	}
	if n, _ := res.RowsAffected(); n > 0 {
		glog.Infof(ctx, "已抬高 %d 个面试账号有效期至 %s（appointment=%d）", n, expires, appointmentId)
	}
}

// EnsureInterviewCanAdmit 点名放行前：配额用尽且不在本轮中则拒绝再放。
func EnsureInterviewCanAdmit(ctx context.Context, userId int64) error {
	if userId <= 0 || !IsInterviewUserId(userId) {
		return nil
	}
	row, err := findInterviewAccount(ctx, "USER_ID", userId)
	if err != nil || row == nil {
		return nil
	}
	if row.JoinSession >= interviewJoinSessionAdmitted {
		return nil
	}
	if row.MaxJoins > 0 && row.UsedJoins >= row.MaxJoins {
		return errs.Bizf("可开会次数已用完，无法再次放行")
	}
	return nil
}

// MarkInterviewSessionAdmitted 主持人点名放行：只发本轮通行证，不扣开会次数。
// 仅从「需等候」进入「已放行」；已在本轮中（含已计次）不改态，避免误开新一轮白嫖。
func MarkInterviewSessionAdmitted(ctx context.Context, userId int64) {
	if userId <= 0 || !IsInterviewUserId(userId) {
		return
	}
	_, err := g.DB().Exec(ctx,
		`UPDATE interview_account
SET JOIN_SESSION = ?,
    SLOT_STARTED_AT = NULL
WHERE USER_ID = ?
  AND JOIN_SESSION = ?
  AND (MAX_JOINS <= 0 OR USED_JOINS < MAX_JOINS)`,
		interviewJoinSessionAdmitted, userId, interviewJoinSessionNone,
	)
	if err != nil {
		glog.Warningf(ctx, "标记面试账号 %d 已放行失败: %v", userId, err)
	}
}

// ClearInterviewJoinSession 主持人拒绝/清场：结束本轮，下次需重新进等候室点名。
func ClearInterviewJoinSession(ctx context.Context, userId int64) {
	if userId <= 0 || !IsInterviewUserId(userId) {
		return
	}
	_, err := g.DB().Exec(ctx,
		`UPDATE interview_account
SET JOIN_SESSION = ?,
    SLOT_STARTED_AT = NULL
WHERE USER_ID = ?`,
		interviewJoinSessionNone, userId,
	)
	if err != nil {
		glog.Warningf(ctx, "清除面试账号 %d 入会会话失败: %v", userId, err)
	}
}

// ConsumeInterviewJoinQuota 已放行后首次成功入会才扣一次配额，并启动本轮面试计时。
func ConsumeInterviewJoinQuota(ctx context.Context, userId int64) {
	if userId <= 0 || !IsInterviewUserId(userId) {
		return
	}
	now := time.Now().Format("2006-01-02 15:04:05")
	_, err := g.DB().Exec(ctx,
		`UPDATE interview_account
SET USED_JOINS = USED_JOINS + 1,
    JOIN_SESSION = ?,
    SLOT_STARTED_AT = ?
WHERE USER_ID = ?
  AND JOIN_SESSION = ?
  AND (MAX_JOINS <= 0 OR USED_JOINS < MAX_JOINS)`,
		interviewJoinSessionActive, now, userId, interviewJoinSessionAdmitted,
	)
	if err != nil {
		glog.Warningf(ctx, "扣减面试账号 %d 开会次数失败: %v", userId, err)
	}
}

// LoadInterviewTimer 组装会中计时；非面试或尚未启动计时返回 nil。
func LoadInterviewTimer(ctx context.Context, userId int64) *v1.InterviewTimerVo {
	if !IsInterviewUserId(userId) {
		return nil
	}
	row, err := findInterviewAccount(ctx, "USER_ID", userId)
	if err != nil || row == nil || row.SlotStartedAt == nil {
		return nil
	}
	slotMin := normalizeInterviewSlotMinutes(row.SlotMinutes)
	started := row.SlotStartedAt.Time
	ends := started.Add(time.Duration(slotMin) * time.Minute)
	now := time.Now()
	remaining := int(ends.Sub(now).Seconds())
	overtime := remaining <= 0
	if remaining < 0 {
		remaining = 0
	}
	return &v1.InterviewTimerVo{
		SlotMinutes:    slotMin,
		OvertimePolicy: normalizeInterviewOvertimePolicy(row.OvertimePolicy),
		StartedAtMs:    started.UnixMilli(),
		EndsAtMs:       ends.UnixMilli(),
		RemainingSec:   remaining,
		Overtime:       overtime,
	}
}

// InterviewForceOverdueRow 强制退出扫描结果。
type InterviewForceOverdueRow struct {
	UserId        int64
	AppointmentId int64
	CandidateName string
}

// ListInterviewForceOverdue 本轮计时已超时且策略为强制退出的账号。
func ListInterviewForceOverdue(ctx context.Context) []InterviewForceOverdueRow {
	var rows []interviewAccountRow
	if err := g.DB().Model("interview_account").Ctx(ctx).
		Where("JOIN_SESSION", interviewJoinSessionActive).
		Where("OVERTIME_POLICY", InterviewOvertimeForce).
		WhereNotNull("SLOT_STARTED_AT").
		Scan(&rows); err != nil {
		glog.Warningf(ctx, "扫描面试强制超时失败: %v", err)
		return nil
	}
	now := time.Now()
	out := make([]InterviewForceOverdueRow, 0)
	for _, r := range rows {
		if r.SlotStartedAt == nil {
			continue
		}
		slotMin := normalizeInterviewSlotMinutes(r.SlotMinutes)
		if now.Before(r.SlotStartedAt.Time.Add(time.Duration(slotMin) * time.Minute)) {
			continue
		}
		out = append(out, InterviewForceOverdueRow{
			UserId:        r.UserId,
			AppointmentId: r.AppointmentId,
			CandidateName: r.CandidateName,
		})
	}
	return out
}

func interviewSessionStatus(session int) string {
	switch session {
	case interviewJoinSessionAdmitted:
		return "admitted"
	case interviewJoinSessionActive:
		return "active"
	default:
		return "idle"
	}
}

// ListInterviewQueue 主持人查看本场面试排队：人数、顺序、每人计划时段。
func ListInterviewQueue(ctx context.Context, appointmentId int64) (*v1.InterviewQueueRes, error) {
	m, err := NewMeetingService(nil).GetDetail(ctx, appointmentId)
	if err != nil || m == nil {
		return nil, errs.Bizf("会议不存在")
	}
	var rows []interviewAccountRow
	if err := g.DB().Model("interview_account").Ctx(ctx).
		Where("APPOINTMENT_ID", appointmentId).
		OrderAsc("QUEUE_ORDER").
		OrderAsc("ID").
		Scan(&rows); err != nil {
		return nil, fmt.Errorf("查询面试排队失败: %w", err)
	}
	startStr := ""
	var cursor time.Time
	if m.StartTime != nil {
		startStr = m.StartTime.Format("Y-m-d H:i")
		cursor = m.StartTime.Time
	} else {
		cursor = time.Now()
	}
	items := make([]v1.InterviewQueueItemVo, 0, len(rows))
	total := 0
	for i, r := range rows {
		slot := normalizeInterviewSlotMinutes(r.SlotMinutes)
		total += slot
		order := r.QueueOrder
		if order <= 0 {
			order = i + 1
		}
		end := cursor.Add(time.Duration(slot) * time.Minute)
		items = append(items, v1.InterviewQueueItemVo{
			UserId:         r.UserId,
			CandidateName:  r.CandidateName,
			Username:       r.Username,
			SlotMinutes:    slot,
			OvertimePolicy: normalizeInterviewOvertimePolicy(r.OvertimePolicy),
			QueueOrder:     order,
			SessionStatus:  interviewSessionStatus(r.JoinSession),
			PlannedStart:   cursor.Format("15:04"),
			PlannedEnd:     end.Format("15:04"),
			MaxJoins:       r.MaxJoins,
			UsedJoins:      r.UsedJoins,
		})
		cursor = end
	}
	return &v1.InterviewQueueRes{
		MeetingId:       appointmentId,
		Title:           m.Title,
		StartTime:       startStr,
		DurationMinutes: total,
		CandidateCount:  len(items),
		Items:           items,
	}, nil
}

// UpdateInterviewQueue 主持人调整顺序与每人时长；整场预计时长随之重算。
func UpdateInterviewQueue(ctx context.Context, appointmentId int64, items []v1.InterviewQueueUpdateItem) (*v1.InterviewQueueRes, error) {
	if appointmentId <= 0 {
		return nil, errs.Bizf("会议不存在")
	}
	if len(items) == 0 {
		return nil, errs.Bizf("请提供面试排队")
	}
	m, err := NewMeetingService(nil).GetDetail(ctx, appointmentId)
	if err != nil || m == nil {
		return nil, errs.Bizf("会议不存在")
	}
	var existing []interviewAccountRow
	if err := g.DB().Model("interview_account").Ctx(ctx).
		Where("APPOINTMENT_ID", appointmentId).
		Scan(&existing); err != nil {
		return nil, fmt.Errorf("查询面试账号失败: %w", err)
	}
	byUser := make(map[int64]interviewAccountRow, len(existing))
	for _, r := range existing {
		byUser[r.UserId] = r
	}
	if len(items) != len(existing) {
		return nil, errs.Bizf("排队人数与本场面试者不符")
	}
	total := 0
	seen := make(map[int64]bool, len(items))
	for _, it := range items {
		if seen[it.UserId] {
			return nil, errs.Bizf("排队中存在重复面试者")
		}
		seen[it.UserId] = true
		if _, ok := byUser[it.UserId]; !ok {
			return nil, errs.Bizf("排队中包含非本场面试者")
		}
		total += normalizeInterviewSlotMinutes(it.SlotMinutes)
	}
	for _, it := range items {
		slot := normalizeInterviewSlotMinutes(it.SlotMinutes)
		order := it.QueueOrder
		if order < 1 {
			order = 1
		}
		if _, err := g.DB().Model("interview_account").Ctx(ctx).
			Where("APPOINTMENT_ID", appointmentId).
			Where("USER_ID", it.UserId).
			Data(g.Map{
				"SLOT_MINUTES": slot,
				"QUEUE_ORDER":  order,
			}).Update(); err != nil {
			return nil, fmt.Errorf("更新面试排队失败: %w", err)
		}
	}
	if _, err := dao.MeetingAppointment.Ctx(ctx).
		Where("ID", appointmentId).
		Data(g.Map{"DURATION_MINUTES": total}).Update(); err != nil {
		glog.Warningf(ctx, "回写面试场时长失败 appointment=%d: %v", appointmentId, err)
	} else {
		SyncInterviewAccountExpiry(ctx, appointmentId, m.StartTime, total)
	}
	return ListInterviewQueue(ctx, appointmentId)
}

// UpdateInterviewRoster 面试修改面板：改题名与开始时间，增删并重排面试者；
// 整场预计时长随名单重算。userId>0 为既有面试者，0 为新增（现场签发账号与口令）。
func UpdateInterviewRoster(ctx context.Context, appointmentId int64, req *v1.InterviewRosterUpdateReq) (*v1.InterviewRosterUpdateRes, error) {
	if appointmentId <= 0 {
		return nil, errs.Bizf("会议不存在")
	}
	if len(req.Items) == 0 {
		return nil, errs.Bizf("请至少保留一位面试者")
	}
	if len(req.Items) > maxInterviewCandidatesPerRoom {
		return nil, errs.Bizf("单场最多 %d 位面试者", maxInterviewCandidatesPerRoom)
	}
	m, err := NewMeetingService(nil).GetDetail(ctx, appointmentId)
	if err != nil || m == nil {
		return nil, errs.Bizf("会议不存在")
	}
	if m.Status != consts.MeetingStatusScheduled {
		return nil, errs.Bizf("只有待开始的面试可以修改")
	}
	startGT, err := gtime.StrToTime(strings.TrimSpace(req.StartTime))
	if err != nil || startGT == nil {
		return nil, errs.Bizf("开始时间格式不正确")
	}

	var existing []interviewAccountRow
	if err := g.DB().Model("interview_account").Ctx(ctx).
		Where("APPOINTMENT_ID", appointmentId).
		OrderAsc("QUEUE_ORDER").
		OrderAsc("ID").
		Scan(&existing); err != nil {
		return nil, fmt.Errorf("查询面试账号失败: %w", err)
	}
	byUser := make(map[int64]interviewAccountRow, len(existing))
	for _, r := range existing {
		byUser[r.UserId] = r
	}

	// 归一化名单：姓名、时长、顺序；同时校验既有面试者身份合法。
	total := 0
	kept := make(map[int64]bool, len(existing))
	for i := range req.Items {
		it := &req.Items[i]
		name := strings.TrimSpace(it.Name)
		if name == "" {
			return nil, errs.Bizf("面试者姓名不能为空")
		}
		if r := []rune(name); len(r) > 32 {
			name = string(r[:32])
		}
		it.Name = name
		it.SlotMinutes = normalizeInterviewSlotMinutes(it.SlotMinutes)
		total += it.SlotMinutes
		if it.UserId > 0 {
			if kept[it.UserId] {
				return nil, errs.Bizf("名单中存在重复面试者")
			}
			if _, ok := byUser[it.UserId]; !ok {
				return nil, errs.Bizf("名单中包含非本场面试者")
			}
			kept[it.UserId] = true
		}
	}
	if total < 1 {
		total = 20
	}

	// 新增账号沿用同场既有口径；本场无既有账号时用默认。有效期至少覆盖到会议结束后 2 小时。
	cfgMaxJoins := 1
	cfgOvertime := InterviewOvertimeRemind
	var cfgExpires *gtime.Time
	if len(existing) > 0 {
		if existing[0].MaxJoins > 0 {
			cfgMaxJoins = existing[0].MaxJoins
		}
		cfgOvertime = normalizeInterviewOvertimePolicy(existing[0].OvertimePolicy)
		cfgExpires = existing[0].ExpiresAt
	}
	minExpires := startGT.Time.Add(time.Duration(total)*time.Minute + 2*time.Hour)
	if cfgExpires == nil || cfgExpires.Time.Before(minExpires) {
		cfgExpires = gtime.NewFromTime(minExpires)
	}
	cfgExpiresStr := cfgExpires.Format("Y-m-d H:i:s")

	// 1) 先删掉被移除的面试者，让新增账号可复用他们释放的登录名。
	removedIds := make([]int64, 0)
	for _, r := range existing {
		if !kept[r.UserId] {
			removedIds = append(removedIds, r.Id)
		}
	}
	if len(removedIds) > 0 {
		if _, err := g.DB().Model("interview_account").Ctx(ctx).WhereIn("ID", removedIds).Delete(); err != nil {
			return nil, fmt.Errorf("移除面试者失败: %w", err)
		}
	}

	// 2) 既有面试者改名/时长/顺序；3) 新增面试者签发账号。
	newAccounts := make([]v1.InterviewAccountVo, 0)
	reserved := make(map[string]bool, len(existing))
	for i := range req.Items {
		it := req.Items[i]
		order := i + 1
		if it.UserId > 0 {
			row := byUser[it.UserId]
			if _, err := g.DB().Model("interview_account").Ctx(ctx).
				Where("ID", row.Id).
				Data(g.Map{
					"CANDIDATE_NAME": it.Name,
					"SLOT_MINUTES":   it.SlotMinutes,
					"QUEUE_ORDER":    order,
				}).Update(); err != nil {
				return nil, fmt.Errorf("更新面试者失败: %w", err)
			}
			reserved[row.Username] = true
			continue
		}
		username, err := generateUniqueInterviewUsername(ctx, it.Name, reserved)
		if err != nil {
			return nil, fmt.Errorf("生成面试者账号失败: %w", err)
		}
		reserved[username] = true
		plainPass := readableInterviewPassword()
		hashed, err := password.Hash(plainPass)
		if err != nil {
			return nil, fmt.Errorf("加密面试者密码失败: %w", err)
		}
		rowId, err := g.DB().Model("interview_account").Ctx(ctx).Data(g.Map{
			"APPOINTMENT_ID":  appointmentId,
			"MEETING_NUMBER":  m.ThirdPartyMeetingNumber,
			"USER_ID":         -(time.Now().UnixNano() + int64(i)),
			"CANDIDATE_NAME":  it.Name,
			"USERNAME":        username,
			"PASSWORD":        hashed,
			"MAX_JOINS":       cfgMaxJoins,
			"USED_JOINS":      0,
			"JOIN_SESSION":    interviewJoinSessionNone,
			"SLOT_MINUTES":    it.SlotMinutes,
			"OVERTIME_POLICY": cfgOvertime,
			"QUEUE_ORDER":     order,
			"EXPIRES_AT":      cfgExpiresStr,
			"CREATED_BY":      m.CreatorId,
		}).InsertAndGetId()
		if err != nil {
			return nil, fmt.Errorf("写入面试账号失败: %w", err)
		}
		userId := interviewUserIdBase + rowId
		if _, err := g.DB().Model("interview_account").Ctx(ctx).
			Where("ID", rowId).Data(g.Map{"USER_ID": userId}).Update(); err != nil {
			return nil, fmt.Errorf("写入面试账号身份失败: %w", err)
		}
		newAccounts = append(newAccounts, v1.InterviewAccountVo{
			CandidateName:  it.Name,
			Username:       username,
			Password:       plainPass,
			MaxJoins:       cfgMaxJoins,
			SlotMinutes:    it.SlotMinutes,
			OvertimePolicy: cfgOvertime,
			ExpiresAt:      cfgExpires.Format("Y-m-d H:i"),
		})
	}

	// 4) 回写会议：题名、开始时间、整场时长（= 各人时长合计）。
	if _, err := dao.MeetingAppointment.Ctx(ctx).Where("ID", appointmentId).
		Data(g.Map{
			"TITLE":            strings.TrimSpace(req.Title),
			"START_TIME":       startGT,
			"DURATION_MINUTES": total,
		}).Update(); err != nil {
		return nil, fmt.Errorf("修改面试失败: %w", err)
	}
	clearScheduleCache()
	// 改期后同步抬高既有账号有效期，避免候选人仍按旧截止时间被拒。
	SyncInterviewAccountExpiry(ctx, appointmentId, startGT, total)

	return &v1.InterviewRosterUpdateRes{
		MeetingId:       appointmentId,
		Title:           strings.TrimSpace(req.Title),
		StartTime:       startGT.Format("Y-m-d H:i"),
		DurationMinutes: total,
		CandidateCount:  len(req.Items),
		Accounts:        newAccounts,
	}, nil
}

// RejectInterviewCandidateFeatures 面试账号只能进指定会议室，开预约/快速会等一律拒绝。
func RejectInterviewCandidateFeatures(userId int64) error {
	if !IsInterviewUserId(userId) {
		return nil
	}
	return errs.Bizf("面试账号仅可进入指定会议室，其它功能不可用")
}

// CleanupExpiredInterviewAccounts 删除已过截止有效期的面试账号；
// 旧版落在 sys_user 的面试临时用户一并软删，避免过期账号长期残留。
func CleanupExpiredInterviewAccounts(ctx context.Context) int {
	now := time.Now().Format("2006-01-02 15:04:05")
	var rows []interviewAccountRow
	if err := g.DB().Model("interview_account").Ctx(ctx).
		Fields("ID", "USER_ID").
		WhereLT("EXPIRES_AT", now).
		Scan(&rows); err != nil {
		glog.Warningf(ctx, "查询过期面试账号失败: %v", err)
		return 0
	}
	if len(rows) == 0 {
		return 0
	}
	ids := make([]int64, 0, len(rows))
	legacyUserIds := make([]int64, 0)
	for _, r := range rows {
		ids = append(ids, r.Id)
		if r.UserId > 0 && !IsInterviewUserId(r.UserId) {
			legacyUserIds = append(legacyUserIds, r.UserId)
		}
	}
	if len(legacyUserIds) > 0 {
		if _, err := dao.SysUser.Ctx(ctx).
			WhereIn(dao.SysUser.Columns().Id, legacyUserIds).
			Where(dao.SysUser.Columns().AccountType, consts.AccountTypeTempUser).
			Data(do.SysUser{DeletedAt: gtime.Now()}).
			Update(); err != nil {
			glog.Warningf(ctx, "软删旧版面试临时用户失败: %v", err)
		}
	}
	if _, err := g.DB().Model("interview_account").Ctx(ctx).WhereIn("ID", ids).Delete(); err != nil {
		glog.Warningf(ctx, "删除过期面试账号失败: %v", err)
		return 0
	}
	return len(ids)
}

func findInterviewAccount(ctx context.Context, column string, value interface{}) (*interviewAccountRow, error) {
	if s, ok := value.(string); ok && strings.TrimSpace(s) == "" {
		return nil, nil
	}
	if n, ok := value.(int64); ok && n <= 0 {
		return nil, nil
	}
	rec, err := g.DB().Model("interview_account").Ctx(ctx).Where(column, value).One()
	if err != nil || rec.IsEmpty() {
		return nil, err
	}
	var row interviewAccountRow
	if err := rec.Struct(&row); err != nil {
		return nil, err
	}
	return &row, nil
}

func isInterviewAccountExpired(row *interviewAccountRow, now time.Time) bool {
	return interviewAccountLoginBlockReason(row, now) != ""
}

// interviewAccountLoginBlockReason 登录门禁：只卡过期。
// 次数用尽不挡登录，否则点名放过后异常退出就再也登不进指定会议室。
func interviewAccountLoginBlockReason(row *interviewAccountRow, now time.Time) string {
	if row == nil {
		return ""
	}
	if row.ExpiresAt != nil && now.After(row.ExpiresAt.Time) {
		return "当前账户已经过期"
	}
	return ""
}

func cleanCandidateNames(raw []string) []string {
	out := make([]string, 0, len(raw))
	for _, s := range raw {
		name := strings.TrimSpace(s)
		if name == "" {
			continue
		}
		if r := []rune(name); len(r) > 32 {
			name = string(r[:32])
		}
		out = append(out, name)
	}
	return out
}

// interviewUsernameBase 中文按全拼小写连写（张三 → zhangsan），英文与数字原样保留。
func interviewUsernameBase(name string) string {
	args := pinyin.NewArgs()
	args.Style = pinyin.Normal
	var b strings.Builder
	for _, r := range name {
		switch {
		case r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)):
			b.WriteRune(unicode.ToLower(r))
		case unicode.Is(unicode.Han, r):
			if py := pinyin.SinglePinyin(r, args); len(py) > 0 {
				b.WriteString(py[0])
			}
		}
	}
	base := b.String()
	if base == "" {
		base = "mianshi"
	}
	if len(base) > 24 {
		base = base[:24]
	}
	return base
}

// generateUniqueInterviewUsername 拼音重名时依次追加 2、3…；同时避开 sys_user 与 interview_account 已有登录名。
func generateUniqueInterviewUsername(ctx context.Context, name string, reserved map[string]bool) (string, error) {
	base := interviewUsernameBase(name)
	for i := 1; i <= 200; i++ {
		candidate := base
		if i > 1 {
			candidate = fmt.Sprintf("%s%d", base, i)
		}
		if reserved[candidate] {
			continue
		}
		taken, err := interviewUsernameTaken(ctx, candidate)
		if err != nil {
			return "", err
		}
		if !taken {
			return candidate, nil
		}
	}
	return fmt.Sprintf("%s%d", base, time.Now().UnixNano()%100000), nil
}

func interviewUsernameTaken(ctx context.Context, username string) (bool, error) {
	cnt, err := dao.SysUser.Ctx(ctx).Where(do.SysUser{Username: username}).Count()
	if err != nil || cnt > 0 {
		return cnt > 0, err
	}
	cnt, err = g.DB().Model("interview_account").Ctx(ctx).Where("USERNAME", username).Count()
	return cnt > 0, err
}

// readableInterviewPassword 生成易读口令：首字母大写的拼读音节 + 4 位数字，如 Bamuko4827。
// 剔除易混淆的 l/o/0/1，便于面试者照抄输入。
func readableInterviewPassword() string {
	const consonants = "bcdfghjkmnprstwz"
	const vowels = "aeiu"
	var b strings.Builder
	for i := 0; i < 3; i++ {
		c := consonants[randIndex(len(consonants))]
		if i == 0 {
			c = byte(unicode.ToUpper(rune(c)))
		}
		b.WriteByte(c)
		b.WriteByte(vowels[randIndex(len(vowels))])
	}
	const digits = "23456789"
	for i := 0; i < 4; i++ {
		b.WriteByte(digits[randIndex(len(digits))])
	}
	return b.String()
}

func randIndex(n int) int {
	v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		return int(time.Now().UnixNano() % int64(n))
	}
	return int(v.Int64())
}
