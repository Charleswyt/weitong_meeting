package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"

	v1 "cloud-conference-backend/api/v1"
	"cloud-conference-backend/internal/consts"
	"cloud-conference-backend/internal/errs"
)

// 培训课堂：课程（老师建）→ 课节（每节一场预约会议）→ 签到 / 作业。
//
// 时间列一律是 VARCHAR(19) 的本地时间串（2006-01-02 15:04:05）：
// SQLite 的 DATETIME 在驱动里会被当 UTC 解析，而本库约定「时间列由 Go 侧写全、按进程时区」，
// 用定长串既避免时区漂移，也让「串比较 = 时间比较」。

const (
	classTimeLayout = "2006-01-02 15:04:05"

	classRoleTeacher = "teacher"
	classRoleStudent = "student"

	classMaxStudents      = 50
	classMaxLessonsBatch  = 40
	classDefaultRemindMin = 10
	classDefaultEndRemind = 5
	classDefaultLateMin   = 10

	classCheckinPresent = "present"
	classCheckinLate    = "late"
	classCheckinLeave   = "leave"
	classCheckinAbsent  = "absent"
)

// ClassService 培训课堂业务。课节背后的会议由 MeetingService 创建与取消。
type ClassService struct {
	meetings *MeetingService
}

func NewClassService(meetings *MeetingService) *ClassService {
	return &ClassService{meetings: meetings}
}

// ---------- 小工具 ----------

func classFmt(t time.Time) string { return t.Format(classTimeLayout) }

func classParse(s string) time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}
	}
	if t, err := time.ParseInLocation(classTimeLayout, s, time.Local); err == nil {
		return t
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.In(time.Local)
	}
	return time.Time{}
}

func classIso(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02T15:04:05-07:00")
}

func classClamp(v, lo, hi, def int) int {
	if v <= 0 {
		return def
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func truncRunes(s string, n int) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}

func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

func int64Args(ids []int64) []interface{} {
	out := make([]interface{}, len(ids))
	for i, v := range ids {
		out[i] = v
	}
	return out
}

// lessonState 课节状态：以会议状态为准，其次看时间。
func lessonState(canceled bool, meetingStatus string, start, end, now time.Time) string {
	if canceled || meetingStatus == consts.MeetingStatusCancelled {
		return "canceled"
	}
	if meetingStatus == consts.MeetingStatusEnded || meetingStatus == consts.MeetingStatusFailed {
		return "finished"
	}
	if meetingStatus == consts.MeetingStatusRunning || meetingStatus == consts.MeetingStatusStarting {
		return "live"
	}
	if !end.IsZero() && !now.Before(end) {
		return "finished"
	}
	return "upcoming"
}

// checkinStatusFor 签到时刻 → present / late。
func checkinStatusFor(start time.Time, lateMin int, at time.Time) string {
	if lateMin <= 0 {
		lateMin = classDefaultLateMin
	}
	if !start.IsZero() && at.After(start.Add(time.Duration(lateMin)*time.Minute)) {
		return classCheckinLate
	}
	return classCheckinPresent
}

func validCheckinStatus(s string) bool {
	switch s {
	case classCheckinPresent, classCheckinLate, classCheckinLeave, classCheckinAbsent:
		return true
	}
	return false
}

// ---------- 行类型 ----------

type classCourseRow struct {
	Id           int64
	Title        string
	Description  string
	TeacherId    int64
	RemindMin    int
	EndRemindMin int
	LateMin      int
	Status       string
	CreatedAt    string
}

func courseFromRecord(r gdb.Record) *classCourseRow {
	return &classCourseRow{
		Id:           r["ID"].Int64(),
		Title:        r["TITLE"].String(),
		Description:  r["DESCRIPTION"].String(),
		TeacherId:    r["TEACHER_ID"].Int64(),
		RemindMin:    r["REMIND_MIN"].Int(),
		EndRemindMin: r["END_REMIND_MIN"].Int(),
		LateMin:      r["LATE_MIN"].Int(),
		Status:       r["STATUS"].String(),
		CreatedAt:    r["CREATED_AT"].String(),
	}
}

type classLessonRow struct {
	Id            int64
	CourseId      int64
	AppointmentId int64
	Title         string
	Start         time.Time
	End           time.Time
	CheckinUntil  time.Time
	Canceled      bool
	MeetingStatus string
	MeetingNo     string
	// 课程冗余，免得每节再查一次课程。
	CourseTitle  string
	TeacherId    int64
	RemindMin    int
	EndRemindMin int
	LateMin      int
}

const lessonSelect = `SELECT l.ID, l.COURSE_ID, l.APPOINTMENT_ID, l.TITLE, l.START_AT, l.END_AT, l.CHECKIN_UNTIL, l.CANCELED,
	c.TITLE AS COURSE_TITLE, c.TEACHER_ID, c.REMIND_MIN, c.END_REMIND_MIN, c.LATE_MIN,
	a.STATUS AS MSTATUS, a.THIRD_PARTY_MEETING_NUMBER AS MNO
FROM class_lesson l
JOIN class_course c ON c.ID = l.COURSE_ID
LEFT JOIN meeting_appointment a ON a.ID = l.APPOINTMENT_ID `

func lessonFromRecord(r gdb.Record) *classLessonRow {
	return &classLessonRow{
		Id:            r["ID"].Int64(),
		CourseId:      r["COURSE_ID"].Int64(),
		AppointmentId: r["APPOINTMENT_ID"].Int64(),
		Title:         r["TITLE"].String(),
		Start:         classParse(r["START_AT"].String()),
		End:           classParse(r["END_AT"].String()),
		CheckinUntil:  classParse(r["CHECKIN_UNTIL"].String()),
		Canceled:      r["CANCELED"].Int() == 1,
		MeetingStatus: r["MSTATUS"].String(),
		MeetingNo:     r["MNO"].String(),
		CourseTitle:   r["COURSE_TITLE"].String(),
		TeacherId:     r["TEACHER_ID"].Int64(),
		RemindMin:     r["REMIND_MIN"].Int(),
		EndRemindMin:  r["END_REMIND_MIN"].Int(),
		LateMin:       r["LATE_MIN"].Int(),
	}
}

func (l *classLessonRow) roleOf(userId int64) string {
	if l.TeacherId == userId {
		return classRoleTeacher
	}
	return classRoleStudent
}

func (l *classLessonRow) checkinOpen(now time.Time) bool {
	return !l.Canceled && !l.CheckinUntil.IsZero() && l.CheckinUntil.After(now)
}

// ---------- 读取 ----------

func (s *ClassService) loadCourse(ctx context.Context, id int64) (*classCourseRow, error) {
	if id <= 0 {
		return nil, errs.Bizf("课程不存在")
	}
	rec, err := g.DB().GetOne(ctx, `SELECT * FROM class_course WHERE ID = ?`, id)
	if err != nil {
		return nil, fmt.Errorf("查询课程失败: %w", err)
	}
	if rec.IsEmpty() {
		return nil, errs.Bizf("课程不存在")
	}
	return courseFromRecord(rec), nil
}

func (s *ClassService) loadLesson(ctx context.Context, id int64) (*classLessonRow, error) {
	if id <= 0 {
		return nil, errs.Bizf("课节不存在")
	}
	rec, err := g.DB().GetOne(ctx, lessonSelect+`WHERE l.ID = ?`, id)
	if err != nil {
		return nil, fmt.Errorf("查询课节失败: %w", err)
	}
	if rec.IsEmpty() {
		return nil, errs.Bizf("课节不存在")
	}
	return lessonFromRecord(rec), nil
}

func (s *ClassService) isStudent(ctx context.Context, courseId, userId int64) (bool, error) {
	n, err := g.DB().GetValue(ctx, `SELECT COUNT(1) FROM class_student WHERE COURSE_ID = ? AND USER_ID = ?`, courseId, userId)
	if err != nil {
		return false, fmt.Errorf("查询学员失败: %w", err)
	}
	return n.Int() > 0, nil
}

// roleIn 取用户在课程里的角色；既不是老师也不是学员返回空串。
func (s *ClassService) roleIn(ctx context.Context, c *classCourseRow, userId int64) (string, error) {
	if c.TeacherId == userId {
		return classRoleTeacher, nil
	}
	ok, err := s.isStudent(ctx, c.Id, userId)
	if err != nil {
		return "", err
	}
	if ok {
		return classRoleStudent, nil
	}
	return "", nil
}

// requireCourse 取课程并校验角色。needTeacher=true 时只放行老师。
func (s *ClassService) requireCourse(ctx context.Context, courseId, userId int64, needTeacher bool) (*classCourseRow, string, error) {
	c, err := s.loadCourse(ctx, courseId)
	if err != nil {
		return nil, "", err
	}
	role, err := s.roleIn(ctx, c, userId)
	if err != nil {
		return nil, "", err
	}
	if role == "" {
		// 与「不存在」同文案，不向无关账号泄露课程。
		return nil, "", errs.Bizf("课程不存在")
	}
	if needTeacher && role != classRoleTeacher {
		return nil, "", errs.Bizf("只有课程老师可以执行这个操作")
	}
	if c.Status != "active" && needTeacher {
		return nil, "", errs.Bizf("这门课程已归档")
	}
	return c, role, nil
}

func (s *ClassService) requireLesson(ctx context.Context, lessonId, userId int64, needTeacher bool) (*classLessonRow, string, error) {
	l, err := s.loadLesson(ctx, lessonId)
	if err != nil {
		return nil, "", err
	}
	c := &classCourseRow{Id: l.CourseId, TeacherId: l.TeacherId}
	role, err := s.roleIn(ctx, c, userId)
	if err != nil {
		return nil, "", err
	}
	if role == "" {
		return nil, "", errs.Bizf("课节不存在")
	}
	if needTeacher && role != classRoleTeacher {
		return nil, "", errs.Bizf("只有课程老师可以执行这个操作")
	}
	return l, role, nil
}

type classUserBrief struct {
	Name     string
	Username string
	Avatar   string
}

func (s *ClassService) userBriefs(ctx context.Context, ids []int64) map[int64]classUserBrief {
	out := make(map[int64]classUserBrief, len(ids))
	if len(ids) == 0 {
		return out
	}
	rows, err := g.DB().GetAll(ctx,
		`SELECT ID, DISPLAY_NAME, USERNAME, AVATAR FROM sys_user WHERE ID IN (`+placeholders(len(ids))+`)`,
		int64Args(ids)...)
	if err != nil {
		glog.Warningf(ctx, "培训课堂查询用户信息失败: %v", err)
		return out
	}
	for _, r := range rows {
		out[r["ID"].Int64()] = classUserBrief{
			Name:     r["DISPLAY_NAME"].String(),
			Username: r["USERNAME"].String(),
			Avatar:   r["AVATAR"].String(),
		}
	}
	return out
}

func (b classUserBrief) label(fallbackId int64) string {
	if n := strings.TrimSpace(b.Name); n != "" {
		return n
	}
	if n := strings.TrimSpace(b.Username); n != "" {
		return n
	}
	return fmt.Sprintf("用户%d", fallbackId)
}

func (s *ClassService) studentIds(ctx context.Context, courseId int64) ([]int64, error) {
	rows, err := g.DB().GetAll(ctx, `SELECT USER_ID FROM class_student WHERE COURSE_ID = ? ORDER BY ID`, courseId)
	if err != nil {
		return nil, fmt.Errorf("查询学员失败: %w", err)
	}
	out := make([]int64, 0, len(rows))
	for _, r := range rows {
		out = append(out, r["USER_ID"].Int64())
	}
	return out, nil
}

// ---------- 课节 VO ----------

// decorateLessons 把课节行补成 VO：状态、我的签到、老师的出勤统计。
func (s *ClassService) decorateLessons(ctx context.Context, rows []*classLessonRow, userId int64, now time.Time) ([]v1.ClassLessonVo, error) {
	out := make([]v1.ClassLessonVo, 0, len(rows))
	if len(rows) == 0 {
		return out, nil
	}
	ids := make([]int64, 0, len(rows))
	courseIds := map[int64]bool{}
	for _, l := range rows {
		ids = append(ids, l.Id)
		courseIds[l.CourseId] = true
	}

	mine := map[int64]string{}
	stat := map[int64]map[string]int{}
	checkinRows, err := g.DB().GetAll(ctx,
		`SELECT LESSON_ID, USER_ID, STATUS FROM class_checkin WHERE LESSON_ID IN (`+placeholders(len(ids))+`)`,
		int64Args(ids)...)
	if err != nil {
		return nil, fmt.Errorf("查询签到失败: %w", err)
	}
	for _, r := range checkinRows {
		lid := r["LESSON_ID"].Int64()
		st := r["STATUS"].String()
		if r["USER_ID"].Int64() == userId {
			mine[lid] = st
		}
		if stat[lid] == nil {
			stat[lid] = map[string]int{}
		}
		stat[lid][st]++
	}

	totals := map[int64]int{}
	for cid := range courseIds {
		n, err := g.DB().GetValue(ctx, `SELECT COUNT(1) FROM class_student WHERE COURSE_ID = ?`, cid)
		if err != nil {
			return nil, fmt.Errorf("统计学员失败: %w", err)
		}
		totals[cid] = n.Int()
	}

	for _, l := range rows {
		role := l.roleOf(userId)
		vo := v1.ClassLessonVo{
			Id:              l.Id,
			CourseId:        l.CourseId,
			CourseTitle:     l.CourseTitle,
			Title:           l.Title,
			MeetingId:       l.AppointmentId,
			MeetingNo:       l.MeetingNo,
			StartTime:       classIso(l.Start),
			EndTime:         classIso(l.End),
			DurationMinutes: int(l.End.Sub(l.Start) / time.Minute),
			State:           lessonState(l.Canceled, l.MeetingStatus, l.Start, l.End, now),
			Role:            role,
			CheckinOpen:     l.checkinOpen(now),
			Total:           totals[l.CourseId],
		}
		if vo.CheckinOpen {
			vo.CheckinUntil = classIso(l.CheckinUntil)
		}
		if role == classRoleStudent {
			vo.MyCheckin = mine[l.Id]
		} else {
			st := stat[l.Id]
			vo.Present, vo.Late, vo.Leave = st[classCheckinPresent], st[classCheckinLate], st[classCheckinLeave]
		}
		out = append(out, vo)
	}
	return out, nil
}

func (s *ClassService) lessonsOfCourse(ctx context.Context, courseId, userId int64, now time.Time) ([]v1.ClassLessonVo, error) {
	recs, err := g.DB().GetAll(ctx, lessonSelect+`WHERE l.COURSE_ID = ? ORDER BY l.START_AT, l.ID`, courseId)
	if err != nil {
		return nil, fmt.Errorf("查询课节失败: %w", err)
	}
	rows := make([]*classLessonRow, 0, len(recs))
	for _, r := range recs {
		rows = append(rows, lessonFromRecord(r))
	}
	return s.decorateLessons(ctx, rows, userId, now)
}

// ---------- 创建课程 / 排课 ----------

type parsedLesson struct {
	title string
	start time.Time
	dur   int
}

func parseLessonInputs(inputs []v1.ClassLessonInput, now time.Time) ([]parsedLesson, error) {
	if len(inputs) > classMaxLessonsBatch {
		return nil, errs.Bizf("一次最多排 %d 节课", classMaxLessonsBatch)
	}
	out := make([]parsedLesson, 0, len(inputs))
	for i, in := range inputs {
		gt, err := gtime.StrToTime(strings.TrimSpace(in.StartTime))
		if err != nil || gt == nil {
			return nil, errs.Bizf("第 %d 节课的开始时间格式不正确", i+1)
		}
		if !gt.Time.After(now) {
			return nil, errs.Bizf("第 %d 节课的开始时间必须晚于当前时间", i+1)
		}
		out = append(out, parsedLesson{
			title: truncRunes(in.Title, 48),
			start: gt.Time,
			dur:   classClamp(in.DurationMinutes, 10, 180, 45),
		})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].start.Before(out[j].start) })
	return out, nil
}

// CreateCourse 建课程 + 学员 + 课节。课节逐节建会，个别失败不影响其余，失败原因随结果返回。
func (s *ClassService) CreateCourse(ctx context.Context, teacherId int64, account string, req *v1.ClassCourseCreateReq) (*v1.ClassCourseCreateRes, error) {
	title := truncRunes(req.Title, 64)
	if title == "" {
		return nil, errs.Bizf("请填写课程名称")
	}
	now := time.Now()
	lessons, err := parseLessonInputs(req.Lessons, now)
	if err != nil {
		return nil, err
	}
	students, err := s.cleanStudentIds(ctx, teacherId, req.StudentIds, nil)
	if err != nil {
		return nil, err
	}

	cid, err := g.DB().Model("class_course").Ctx(ctx).Data(g.Map{
		"TITLE":          title,
		"DESCRIPTION":    truncRunes(req.Description, 1000),
		"TEACHER_ID":     teacherId,
		"REMIND_MIN":     classClamp(req.RemindMin, 1, 120, classDefaultRemindMin),
		"END_REMIND_MIN": classClamp(req.EndRemindMin, 1, 60, classDefaultEndRemind),
		"LATE_MIN":       classClamp(req.LateMin, 1, 120, classDefaultLateMin),
		"STATUS":         "active",
		"CREATED_AT":     classFmt(now),
	}).InsertAndGetId()
	if err != nil {
		return nil, fmt.Errorf("创建课程失败: %w", err)
	}
	if err := s.insertStudents(ctx, cid, students, now); err != nil {
		return nil, err
	}

	course, _ := s.loadCourse(ctx, cid)
	created, failed := s.scheduleLessons(ctx, course, teacherId, account, lessons, req.CloudRecord, students, 0)
	vo, err := s.courseVo(ctx, course, teacherId, now)
	if err != nil {
		return nil, err
	}
	lessonVos, err := s.lessonsByIds(ctx, created, teacherId, now)
	if err != nil {
		return nil, err
	}
	return &v1.ClassCourseCreateRes{Course: *vo, Failed: failed, Lessons: lessonVos}, nil
}

func (s *ClassService) lessonsByIds(ctx context.Context, ids []int64, userId int64, now time.Time) ([]v1.ClassLessonVo, error) {
	if len(ids) == 0 {
		return []v1.ClassLessonVo{}, nil
	}
	recs, err := g.DB().GetAll(ctx,
		lessonSelect+`WHERE l.ID IN (`+placeholders(len(ids))+`) ORDER BY l.START_AT, l.ID`, int64Args(ids)...)
	if err != nil {
		return nil, fmt.Errorf("查询课节失败: %w", err)
	}
	rows := make([]*classLessonRow, 0, len(recs))
	for _, r := range recs {
		rows = append(rows, lessonFromRecord(r))
	}
	return s.decorateLessons(ctx, rows, userId, now)
}

// scheduleLessons 逐节建会并写 class_lesson。seqBase 是该课程已有课节数，用来给默认标题编号。
func (s *ClassService) scheduleLessons(
	ctx context.Context, course *classCourseRow, teacherId int64, account string,
	lessons []parsedLesson, cloudRecord bool, studentIds []int64, seqBase int,
) (created []int64, failed []string) {
	for i, ls := range lessons {
		title := ls.title
		if title == "" {
			title = fmt.Sprintf("%s · 第%d节", course.Title, seqBase+i+1)
		}
		label := fmt.Sprintf("%s（%s）", title, ls.start.Format("01-02 15:04"))
		m, reason, err := s.meetings.Schedule(ctx, teacherId, &ScheduleInput{
			Title:           truncRunes(title, 64),
			StartTime:       classFmt(ls.start),
			DurationMinutes: ls.dur,
			CloudRecord:     cloudRecord,
			MuteOnJoin:      true,
			AllowWaiting:    true,
			HostAccount:     account,
			ParticipantIds:  studentIds,
			LaunchKind:      "class",
		})
		if err != nil {
			msg := errs.BizMessage(err)
			if msg == "" {
				glog.Errorf(ctx, "培训课堂建课节会议失败 course=%d: %v", course.Id, err)
				msg = "系统异常"
			}
			failed = append(failed, label+"："+msg)
			continue
		}
		if reason != "" {
			failed = append(failed, label+"："+reason)
			continue
		}
		lid, err := g.DB().Model("class_lesson").Ctx(ctx).Data(g.Map{
			"COURSE_ID":      course.Id,
			"APPOINTMENT_ID": m.Id,
			"TITLE":          title,
			"START_AT":       classFmt(ls.start),
			"END_AT":         classFmt(ls.start.Add(time.Duration(ls.dur) * time.Minute)),
			"CHECKIN_UNTIL":  "",
			"CANCELED":       0,
			"CREATED_AT":     classFmt(time.Now()),
		}).InsertAndGetId()
		if err != nil {
			glog.Errorf(ctx, "培训课堂写课节失败 course=%d meeting=%d: %v", course.Id, m.Id, err)
			failed = append(failed, label+"：课节记录写入失败")
			continue
		}
		created = append(created, lid)
	}
	return created, failed
}

// cleanStudentIds 过滤学员 id：去重、去掉老师自己、去掉面试临时账号、必须是真实用户、总数不超上限。
// existing 是已在名单里的人，用来算总数并避免重复。
func (s *ClassService) cleanStudentIds(ctx context.Context, teacherId int64, ids []int64, existing []int64) ([]int64, error) {
	have := map[int64]bool{}
	for _, id := range existing {
		have[id] = true
	}
	seen := map[int64]bool{}
	cand := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 || id == teacherId || IsInterviewUserId(id) || seen[id] || have[id] {
			continue
		}
		seen[id] = true
		cand = append(cand, id)
	}
	if len(cand) == 0 {
		return []int64{}, nil
	}
	briefs := s.userBriefs(ctx, cand)
	valid := make([]int64, 0, len(cand))
	for _, id := range cand {
		if _, ok := briefs[id]; ok {
			valid = append(valid, id)
		}
	}
	if len(existing)+len(valid) > classMaxStudents {
		return nil, errs.Bizf("每门课程最多 %d 名学员，当前已有 %d 名", classMaxStudents, len(existing))
	}
	return valid, nil
}

func (s *ClassService) insertStudents(ctx context.Context, courseId int64, ids []int64, now time.Time) error {
	for _, id := range ids {
		if _, err := g.DB().Exec(ctx,
			`INSERT OR IGNORE INTO class_student (COURSE_ID, USER_ID, CREATED_AT) VALUES (?, ?, ?)`,
			courseId, id, classFmt(now)); err != nil {
			return fmt.Errorf("写入学员失败: %w", err)
		}
	}
	return nil
}

// upcomingAppointmentIds 课程里还没开始的课节对应的会议 id（改名单时要同步受邀）。
func (s *ClassService) upcomingAppointmentIds(ctx context.Context, courseId int64) ([]int64, error) {
	rows, err := g.DB().GetAll(ctx, `SELECT l.APPOINTMENT_ID FROM class_lesson l
LEFT JOIN meeting_appointment a ON a.ID = l.APPOINTMENT_ID
WHERE l.COURSE_ID = ? AND l.CANCELED = 0 AND (a.STATUS IS NULL OR a.STATUS = ?)`, courseId, consts.MeetingStatusScheduled)
	if err != nil {
		return nil, fmt.Errorf("查询未开始课节失败: %w", err)
	}
	out := make([]int64, 0, len(rows))
	for _, r := range rows {
		out = append(out, r["APPOINTMENT_ID"].Int64())
	}
	return out, nil
}

// AddLessons 给已有课程追加课节。
func (s *ClassService) AddLessons(ctx context.Context, teacherId int64, account string, req *v1.ClassLessonsAddReq) (*v1.ClassLessonsAddRes, error) {
	course, _, err := s.requireCourse(ctx, req.Id, teacherId, true)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	lessons, err := parseLessonInputs(req.Lessons, now)
	if err != nil {
		return nil, err
	}
	students, err := s.studentIds(ctx, course.Id)
	if err != nil {
		return nil, err
	}
	n, err := g.DB().GetValue(ctx, `SELECT COUNT(1) FROM class_lesson WHERE COURSE_ID = ?`, course.Id)
	if err != nil {
		return nil, fmt.Errorf("统计课节失败: %w", err)
	}
	created, failed := s.scheduleLessons(ctx, course, teacherId, account, lessons, req.CloudRecord, students, n.Int())
	vos, err := s.lessonsByIds(ctx, created, teacherId, now)
	if err != nil {
		return nil, err
	}
	return &v1.ClassLessonsAddRes{Lessons: vos, Failed: failed}, nil
}

// UpdateLesson 改课节标题 / 时间 / 时长（仅未开始）。
func (s *ClassService) UpdateLesson(ctx context.Context, teacherId int64, account string, lessonId int64, in v1.ClassLessonInput) (*v1.ClassLessonVo, error) {
	l, _, err := s.requireLesson(ctx, lessonId, teacherId, true)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	if lessonState(l.Canceled, l.MeetingStatus, l.Start, l.End, now) != "upcoming" {
		return nil, errs.Bizf("只有未开始的课节可以修改")
	}
	parsed, err := parseLessonInputs([]v1.ClassLessonInput{in}, now)
	if err != nil {
		return nil, err
	}
	p := parsed[0]
	title := p.title
	if title == "" {
		title = l.Title
	}
	appt, err := s.meetings.GetDetail(ctx, l.AppointmentId)
	if err != nil {
		return nil, err
	}
	if _, _, err := s.meetings.Update(ctx, l.AppointmentId, &ScheduleInput{
		Title:           truncRunes(title, 64),
		StartTime:       classFmt(p.start),
		DurationMinutes: p.dur,
		CloudRecord:     appt.CloudRecord == 1,
		MuteOnJoin:      appt.MuteOnJoin == 1,
		CameraOffOnJoin: appt.CameraOffOnJoin == 1,
		AllowWaiting:    appt.AllowWaiting == 1,
		HostAccount:     account,
	}, teacherId, account); err != nil {
		return nil, err
	}
	if _, err := g.DB().Exec(ctx, `UPDATE class_lesson SET TITLE = ?, START_AT = ?, END_AT = ? WHERE ID = ?`,
		title, classFmt(p.start), classFmt(p.start.Add(time.Duration(p.dur)*time.Minute)), lessonId); err != nil {
		return nil, fmt.Errorf("更新课节失败: %w", err)
	}
	vos, err := s.lessonsByIds(ctx, []int64{lessonId}, teacherId, now)
	if err != nil || len(vos) == 0 {
		return nil, err
	}
	return &vos[0], nil
}

// CancelLesson 取消未开始的课节（连带取消那场会议）。
func (s *ClassService) CancelLesson(ctx context.Context, teacherId int64, account string, lessonId int64) error {
	l, _, err := s.requireLesson(ctx, lessonId, teacherId, true)
	if err != nil {
		return err
	}
	if lessonState(l.Canceled, l.MeetingStatus, l.Start, l.End, time.Now()) != "upcoming" {
		return errs.Bizf("只有未开始的课节可以取消")
	}
	if _, err := s.meetings.Cancel(ctx, l.AppointmentId, teacherId, account); err != nil {
		return err
	}
	_, err = g.DB().Exec(ctx, `UPDATE class_lesson SET CANCELED = 1, CHECKIN_UNTIL = '' WHERE ID = ?`, lessonId)
	return err
}

// ---------- 课程列表 / 详情 ----------

func (s *ClassService) courseVo(ctx context.Context, c *classCourseRow, userId int64, now time.Time) (*v1.ClassCourseVo, error) {
	role, err := s.roleIn(ctx, c, userId)
	if err != nil {
		return nil, err
	}
	if role == "" {
		role = classRoleStudent
	}
	briefs := s.userBriefs(ctx, []int64{c.TeacherId})
	vo := &v1.ClassCourseVo{
		Id: c.Id, Title: c.Title, Description: c.Description, TeacherId: c.TeacherId,
		TeacherName: briefs[c.TeacherId].label(c.TeacherId),
		Role:        role, Status: c.Status,
		RemindMin: c.RemindMin, EndRemindMin: c.EndRemindMin, LateMin: c.LateMin,
		CreatedAt: classIso(classParse(c.CreatedAt)),
	}
	n, err := g.DB().GetValue(ctx, `SELECT COUNT(1) FROM class_student WHERE COURSE_ID = ?`, c.Id)
	if err != nil {
		return nil, fmt.Errorf("统计学员失败: %w", err)
	}
	vo.StudentCount = n.Int()

	lessons, err := s.lessonsOfCourse(ctx, c.Id, userId, now)
	if err != nil {
		return nil, err
	}
	for i := range lessons {
		l := lessons[i]
		if l.State == "canceled" {
			continue
		}
		vo.LessonCount++
		if l.State == "finished" {
			vo.FinishedLessons++
			continue
		}
		if vo.NextLesson == nil {
			cp := l
			vo.NextLesson = &cp
		}
	}
	if role == classRoleTeacher {
		v, err := g.DB().GetValue(ctx, `SELECT COUNT(1) FROM class_submission s
JOIN class_homework h ON h.ID = s.HOMEWORK_ID
WHERE h.COURSE_ID = ? AND h.DELETED = 0 AND s.GRADED_AT = ''`, c.Id)
		if err != nil {
			return nil, fmt.Errorf("统计待批改失败: %w", err)
		}
		vo.PendingHomework = v.Int()
	} else {
		v, err := g.DB().GetValue(ctx, `SELECT COUNT(1) FROM class_homework h
WHERE h.COURSE_ID = ? AND h.DELETED = 0
AND NOT EXISTS (SELECT 1 FROM class_submission s WHERE s.HOMEWORK_ID = h.ID AND s.USER_ID = ?)`, c.Id, userId)
		if err != nil {
			return nil, fmt.Errorf("统计待交作业失败: %w", err)
		}
		vo.PendingHomework = v.Int()
	}
	return vo, nil
}

// ListCourses 我教的 + 我学的（已归档的不在默认列表里）。
func (s *ClassService) ListCourses(ctx context.Context, userId int64) ([]v1.ClassCourseVo, error) {
	recs, err := g.DB().GetAll(ctx, `SELECT * FROM class_course
WHERE STATUS = 'active' AND (TEACHER_ID = ? OR ID IN (SELECT COURSE_ID FROM class_student WHERE USER_ID = ?))
ORDER BY ID DESC`, userId, userId)
	if err != nil {
		return nil, fmt.Errorf("查询课程失败: %w", err)
	}
	now := time.Now()
	out := make([]v1.ClassCourseVo, 0, len(recs))
	for _, r := range recs {
		vo, err := s.courseVo(ctx, courseFromRecord(r), userId, now)
		if err != nil {
			return nil, err
		}
		out = append(out, *vo)
	}
	return out, nil
}

func (s *ClassService) CourseDetail(ctx context.Context, userId, courseId int64) (*v1.ClassCourseDetailRes, error) {
	c, role, err := s.requireCourse(ctx, courseId, userId, false)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	vo, err := s.courseVo(ctx, c, userId, now)
	if err != nil {
		return nil, err
	}
	ids, err := s.studentIds(ctx, c.Id)
	if err != nil {
		return nil, err
	}
	briefs := s.userBriefs(ctx, ids)
	students := make([]v1.ClassStudentVo, 0, len(ids))
	for _, id := range ids {
		b := briefs[id]
		students = append(students, v1.ClassStudentVo{UserId: id, DisplayName: b.label(id), Username: b.Username, Avatar: b.Avatar})
	}
	lessons, err := s.lessonsOfCourse(ctx, c.Id, userId, now)
	if err != nil {
		return nil, err
	}
	hw, err := s.homeworkList(ctx, c, role, userId, now)
	if err != nil {
		return nil, err
	}
	return &v1.ClassCourseDetailRes{Course: *vo, Students: students, Lessons: lessons, Homework: hw}, nil
}

// UpdateCourse 改课程名、简介与提醒规则。
func (s *ClassService) UpdateCourse(ctx context.Context, userId int64, req *v1.ClassCourseUpdateReq) error {
	c, _, err := s.requireCourse(ctx, req.Id, userId, true)
	if err != nil {
		return err
	}
	title := truncRunes(req.Title, 64)
	if title == "" {
		return errs.Bizf("请填写课程名称")
	}
	_, err = g.DB().Exec(ctx, `UPDATE class_course SET TITLE = ?, DESCRIPTION = ?, REMIND_MIN = ?, END_REMIND_MIN = ?, LATE_MIN = ? WHERE ID = ?`,
		title, truncRunes(req.Description, 1000),
		classClamp(req.RemindMin, 1, 120, c.RemindMin),
		classClamp(req.EndRemindMin, 1, 60, c.EndRemindMin),
		classClamp(req.LateMin, 1, 120, c.LateMin), c.Id)
	return err
}

// ArchiveCourse 归档课程：未开始的课节全部取消。已上过的课与作业记录保留。
func (s *ClassService) ArchiveCourse(ctx context.Context, userId int64, account string, courseId int64) error {
	c, _, err := s.requireCourse(ctx, courseId, userId, true)
	if err != nil {
		return err
	}
	recs, err := g.DB().GetAll(ctx, lessonSelect+`WHERE l.COURSE_ID = ?`, c.Id)
	if err != nil {
		return fmt.Errorf("查询课节失败: %w", err)
	}
	now := time.Now()
	for _, r := range recs {
		l := lessonFromRecord(r)
		if lessonState(l.Canceled, l.MeetingStatus, l.Start, l.End, now) != "upcoming" {
			continue
		}
		if _, err := s.meetings.Cancel(ctx, l.AppointmentId, userId, account); err != nil {
			glog.Warningf(ctx, "归档课程 %d 取消课节会议 %d 失败: %v", c.Id, l.AppointmentId, err)
		}
		if _, err := g.DB().Exec(ctx, `UPDATE class_lesson SET CANCELED = 1, CHECKIN_UNTIL = '' WHERE ID = ?`, l.Id); err != nil {
			return err
		}
	}
	_, err = g.DB().Exec(ctx, `UPDATE class_course SET STATUS = 'archived' WHERE ID = ?`, c.Id)
	return err
}

// ---------- 学员 ----------

func (s *ClassService) AddStudents(ctx context.Context, userId, courseId int64, ids []int64) error {
	c, _, err := s.requireCourse(ctx, courseId, userId, true)
	if err != nil {
		return err
	}
	have, err := s.studentIds(ctx, c.Id)
	if err != nil {
		return err
	}
	add, err := s.cleanStudentIds(ctx, c.TeacherId, ids, have)
	if err != nil {
		return err
	}
	if len(add) == 0 {
		return nil
	}
	if err := s.insertStudents(ctx, c.Id, add, time.Now()); err != nil {
		return err
	}
	appts, err := s.upcomingAppointmentIds(ctx, c.Id)
	if err != nil {
		return err
	}
	for _, a := range appts {
		// 受邀上限 50 与学员上限一致，这里不会越界；写不进去只记日志，不让整次添加失败。
		if err := PersistInvitees(ctx, a, add); err != nil {
			glog.Warningf(ctx, "课程 %d 同步新学员到会议 %d 失败: %v", c.Id, a, err)
		}
	}
	clearScheduleCache()
	return nil
}

func (s *ClassService) RemoveStudent(ctx context.Context, userId, courseId, studentId int64) error {
	c, _, err := s.requireCourse(ctx, courseId, userId, true)
	if err != nil {
		return err
	}
	if _, err := g.DB().Exec(ctx, `DELETE FROM class_student WHERE COURSE_ID = ? AND USER_ID = ?`, c.Id, studentId); err != nil {
		return err
	}
	appts, err := s.upcomingAppointmentIds(ctx, c.Id)
	if err != nil {
		return err
	}
	for _, a := range appts {
		if _, err := g.DB().Exec(ctx, `DELETE FROM meeting_participant WHERE APPOINTMENT_ID = ? AND USER_ID = ?`, a, studentId); err != nil {
			glog.Warningf(ctx, "课程 %d 从会议 %d 移除学员失败: %v", c.Id, a, err)
		}
	}
	clearScheduleCache()
	return nil
}

// ---------- 课表 ----------

// Schedule 我的课表：[from, to) 内我教的和我学的所有课节。from/to 为空时取今天起 30 天。
func (s *ClassService) Schedule(ctx context.Context, userId int64, from, to string) ([]v1.ClassLessonVo, error) {
	now := time.Now()
	f := classParse(from)
	if f.IsZero() {
		f = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	}
	t := classParse(to)
	if t.IsZero() || !t.After(f) {
		t = f.AddDate(0, 0, 30)
	}
	if t.Sub(f) > 120*24*time.Hour {
		t = f.Add(120 * 24 * time.Hour)
	}
	return s.myLessons(ctx, userId, f, t, now)
}

func (s *ClassService) myLessons(ctx context.Context, userId int64, from, to, now time.Time) ([]v1.ClassLessonVo, error) {
	recs, err := g.DB().GetAll(ctx, lessonSelect+`WHERE c.STATUS = 'active'
AND (c.TEACHER_ID = ? OR c.ID IN (SELECT COURSE_ID FROM class_student WHERE USER_ID = ?))
AND l.START_AT >= ? AND l.START_AT < ?
ORDER BY l.START_AT, l.ID`, userId, userId, classFmt(from), classFmt(to))
	if err != nil {
		return nil, fmt.Errorf("查询课表失败: %w", err)
	}
	rows := make([]*classLessonRow, 0, len(recs))
	for _, r := range recs {
		rows = append(rows, lessonFromRecord(r))
	}
	return s.decorateLessons(ctx, rows, userId, now)
}

// ---------- 签到 ----------

// LessonDetail 课节详情：老师看到全员出勤表，学员只看到自己这一行。
func (s *ClassService) LessonDetail(ctx context.Context, userId, lessonId int64) (*v1.ClassLessonDetailRes, error) {
	l, role, err := s.requireLesson(ctx, lessonId, userId, false)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	vos, err := s.decorateLessons(ctx, []*classLessonRow{l}, userId, now)
	if err != nil {
		return nil, err
	}
	rows, err := s.checkinRoster(ctx, l)
	if err != nil {
		return nil, err
	}
	if role == classRoleStudent {
		mine := make([]v1.ClassCheckinRowVo, 0, 1)
		for _, r := range rows {
			if r.UserId == userId {
				mine = append(mine, r)
			}
		}
		rows = mine
	}
	return &v1.ClassLessonDetailRes{Lesson: vos[0], Checkins: rows}, nil
}

func (s *ClassService) checkinRoster(ctx context.Context, l *classLessonRow) ([]v1.ClassCheckinRowVo, error) {
	ids, err := s.studentIds(ctx, l.CourseId)
	if err != nil {
		return nil, err
	}
	recs, err := g.DB().GetAll(ctx, `SELECT USER_ID, STATUS, CHECKED_AT FROM class_checkin WHERE LESSON_ID = ?`, l.Id)
	if err != nil {
		return nil, fmt.Errorf("查询签到失败: %w", err)
	}
	type rec struct{ status, at string }
	byUser := map[int64]rec{}
	for _, r := range recs {
		byUser[r["USER_ID"].Int64()] = rec{r["STATUS"].String(), r["CHECKED_AT"].String()}
	}
	briefs := s.userBriefs(ctx, ids)
	out := make([]v1.ClassCheckinRowVo, 0, len(ids))
	for _, id := range ids {
		row := v1.ClassCheckinRowVo{UserId: id, DisplayName: briefs[id].label(id), Status: classCheckinAbsent}
		if r, ok := byUser[id]; ok {
			row.Status = r.status
			row.CheckedAt = classIso(classParse(r.at))
		}
		out = append(out, row)
	}
	return out, nil
}

// OpenCheckin 老师发起签到：minutes 分钟内学员可签。重复发起 = 重新计时（已签的不受影响）。
func (s *ClassService) OpenCheckin(ctx context.Context, teacherId, lessonId int64, minutes int) (*v1.ClassLessonVo, error) {
	l, _, err := s.requireLesson(ctx, lessonId, teacherId, true)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	st := lessonState(l.Canceled, l.MeetingStatus, l.Start, l.End, now)
	if st == "canceled" || st == "finished" {
		return nil, errs.Bizf("这节课已经结束或被取消，不能发起签到")
	}
	until := now.Add(time.Duration(classClamp(minutes, 1, 60, 5)) * time.Minute)
	if _, err := g.DB().Exec(ctx, `UPDATE class_lesson SET CHECKIN_UNTIL = ? WHERE ID = ?`, classFmt(until), l.Id); err != nil {
		return nil, fmt.Errorf("发起签到失败: %w", err)
	}
	return s.oneLesson(ctx, lessonId, teacherId)
}

func (s *ClassService) CloseCheckin(ctx context.Context, teacherId, lessonId int64) (*v1.ClassLessonVo, error) {
	if _, _, err := s.requireLesson(ctx, lessonId, teacherId, true); err != nil {
		return nil, err
	}
	if _, err := g.DB().Exec(ctx, `UPDATE class_lesson SET CHECKIN_UNTIL = '' WHERE ID = ?`, lessonId); err != nil {
		return nil, fmt.Errorf("结束签到失败: %w", err)
	}
	return s.oneLesson(ctx, lessonId, teacherId)
}

func (s *ClassService) oneLesson(ctx context.Context, lessonId, userId int64) (*v1.ClassLessonVo, error) {
	vos, err := s.lessonsByIds(ctx, []int64{lessonId}, userId, time.Now())
	if err != nil {
		return nil, err
	}
	if len(vos) == 0 {
		return nil, errs.Bizf("课节不存在")
	}
	return &vos[0], nil
}

// Checkin 学员签到。签到窗口外一律拒绝；已签过的重复点击当作成功。
func (s *ClassService) Checkin(ctx context.Context, userId, lessonId int64) (string, error) {
	l, role, err := s.requireLesson(ctx, lessonId, userId, false)
	if err != nil {
		return "", err
	}
	if role != classRoleStudent {
		return "", errs.Bizf("老师不需要签到")
	}
	now := time.Now()
	if !l.checkinOpen(now) {
		return "", errs.Bizf("老师还没有发起签到，或签到已经结束")
	}
	old, err := g.DB().GetValue(ctx, `SELECT STATUS FROM class_checkin WHERE LESSON_ID = ? AND USER_ID = ?`, lessonId, userId)
	if err != nil {
		return "", fmt.Errorf("查询签到失败: %w", err)
	}
	if st := old.String(); st == classCheckinPresent || st == classCheckinLate {
		return st, nil
	}
	status := checkinStatusFor(l.Start, l.LateMin, now)
	if err := s.upsertCheckin(ctx, lessonId, userId, status, now); err != nil {
		return "", err
	}
	return status, nil
}

func (s *ClassService) upsertCheckin(ctx context.Context, lessonId, userId int64, status string, at time.Time) error {
	_, err := g.DB().Exec(ctx, `INSERT INTO class_checkin (LESSON_ID, USER_ID, STATUS, CHECKED_AT) VALUES (?, ?, ?, ?)
ON CONFLICT(LESSON_ID, USER_ID) DO UPDATE SET STATUS = excluded.STATUS, CHECKED_AT = excluded.CHECKED_AT`,
		lessonId, userId, status, classFmt(at))
	if err != nil {
		return fmt.Errorf("记录签到失败: %w", err)
	}
	return nil
}

// MarkCheckin 老师手动改某位学员的出勤（补签 / 请假 / 缺勤）。
func (s *ClassService) MarkCheckin(ctx context.Context, teacherId, lessonId, studentId int64, status string) error {
	l, _, err := s.requireLesson(ctx, lessonId, teacherId, true)
	if err != nil {
		return err
	}
	if !validCheckinStatus(status) {
		return errs.Bizf("出勤状态只能是已到 / 迟到 / 请假 / 缺勤")
	}
	ok, err := s.isStudent(ctx, l.CourseId, studentId)
	if err != nil {
		return err
	}
	if !ok {
		return errs.Bizf("该用户不是本课程学员")
	}
	if status == classCheckinAbsent {
		_, err = g.DB().Exec(ctx, `DELETE FROM class_checkin WHERE LESSON_ID = ? AND USER_ID = ?`, lessonId, studentId)
		return err
	}
	return s.upsertCheckin(ctx, lessonId, studentId, status, time.Now())
}

// LessonOwner 课节对应的会议 id 与老师 id，供 controller 往会议房间推 WS 事件。
func (s *ClassService) LessonOwner(ctx context.Context, lessonId int64) (meetingId, teacherId int64, err error) {
	l, err := s.loadLesson(ctx, lessonId)
	if err != nil {
		return 0, 0, err
	}
	return l.AppointmentId, l.TeacherId, nil
}

// CourseMeetingIds 课程里所有课节对应的会议 id（作业发布时向正在上课的房间广播）。
func (s *ClassService) LiveMeetingIds(ctx context.Context, courseId int64) []int64 {
	recs, err := g.DB().GetAll(ctx, lessonSelect+`WHERE l.COURSE_ID = ? AND l.CANCELED = 0`, courseId)
	if err != nil {
		return nil
	}
	now := time.Now()
	out := []int64{}
	for _, r := range recs {
		l := lessonFromRecord(r)
		if lessonState(l.Canceled, l.MeetingStatus, l.Start, l.End, now) == "live" {
			out = append(out, l.AppointmentId)
		}
	}
	return out
}

// ---------- 会中上下文 ----------

// ContextByMeeting 会中页用。不是课堂会议、或我与这门课无关，一律回 isClass=false。
func (s *ClassService) ContextByMeeting(ctx context.Context, userId, meetingId int64) (*v1.ClassContextRes, error) {
	rec, err := g.DB().GetOne(ctx, lessonSelect+`WHERE l.APPOINTMENT_ID = ?`, meetingId)
	if err != nil {
		return nil, fmt.Errorf("查询课节失败: %w", err)
	}
	if rec.IsEmpty() {
		return &v1.ClassContextRes{}, nil
	}
	l := lessonFromRecord(rec)
	c := &classCourseRow{Id: l.CourseId, TeacherId: l.TeacherId}
	role, err := s.roleIn(ctx, c, userId)
	if err != nil {
		return nil, err
	}
	if role == "" {
		return &v1.ClassContextRes{}, nil
	}
	vos, err := s.decorateLessons(ctx, []*classLessonRow{l}, userId, time.Now())
	if err != nil {
		return nil, err
	}
	res := &v1.ClassContextRes{
		IsClass: true, Role: role, Lesson: &vos[0],
		RemindMin: l.RemindMin, EndRemindMin: l.EndRemindMin,
	}
	if role == classRoleStudent {
		v, err := g.DB().GetValue(ctx, `SELECT COUNT(1) FROM class_homework h
WHERE h.COURSE_ID = ? AND h.DELETED = 0
AND NOT EXISTS (SELECT 1 FROM class_submission s WHERE s.HOMEWORK_ID = h.ID AND s.USER_ID = ?)`, l.CourseId, userId)
		if err == nil {
			res.PendingHomework = v.Int()
		}
	}
	return res, nil
}

// ---------- 作业 ----------

type classHomeworkRow struct {
	Id        int64
	CourseId  int64
	LessonId  int64
	Title     string
	Content   string
	Due       time.Time
	FullScore int
	CreatedAt time.Time
	Deleted   bool
}

func homeworkFromRecord(r gdb.Record) *classHomeworkRow {
	return &classHomeworkRow{
		Id:        r["ID"].Int64(),
		CourseId:  r["COURSE_ID"].Int64(),
		LessonId:  r["LESSON_ID"].Int64(),
		Title:     r["TITLE"].String(),
		Content:   r["CONTENT"].String(),
		Due:       classParse(r["DUE_AT"].String()),
		FullScore: r["FULL_SCORE"].Int(),
		CreatedAt: classParse(r["CREATED_AT"].String()),
		Deleted:   r["DELETED"].Int() == 1,
	}
}

func (s *ClassService) loadHomework(ctx context.Context, id int64) (*classHomeworkRow, error) {
	rec, err := g.DB().GetOne(ctx, `SELECT * FROM class_homework WHERE ID = ? AND DELETED = 0`, id)
	if err != nil {
		return nil, fmt.Errorf("查询作业失败: %w", err)
	}
	if rec.IsEmpty() {
		return nil, errs.Bizf("作业不存在")
	}
	return homeworkFromRecord(rec), nil
}

// PublishHomework 老师布置作业。
func (s *ClassService) PublishHomework(ctx context.Context, teacherId int64, req *v1.ClassHomeworkPublishReq) (*v1.ClassHomeworkVo, error) {
	c, _, err := s.requireCourse(ctx, req.Id, teacherId, true)
	if err != nil {
		return nil, err
	}
	due, err := gtime.StrToTime(strings.TrimSpace(req.DueTime))
	if err != nil || due == nil {
		return nil, errs.Bizf("截止时间格式不正确")
	}
	now := time.Now()
	if !due.Time.After(now) {
		return nil, errs.Bizf("截止时间必须晚于当前时间")
	}
	title, content := truncRunes(req.Title, 100), strings.TrimSpace(req.Content)
	if title == "" || content == "" {
		return nil, errs.Bizf("请填写作业标题和要求")
	}
	if req.LessonId > 0 {
		n, err := g.DB().GetValue(ctx, `SELECT COUNT(1) FROM class_lesson WHERE ID = ? AND COURSE_ID = ?`, req.LessonId, c.Id)
		if err != nil {
			return nil, fmt.Errorf("校验课节失败: %w", err)
		}
		if n.Int() == 0 {
			return nil, errs.Bizf("所选课节不属于这门课程")
		}
	}
	id, err := g.DB().Model("class_homework").Ctx(ctx).Data(g.Map{
		"COURSE_ID":  c.Id,
		"LESSON_ID":  req.LessonId,
		"TITLE":      title,
		"CONTENT":    truncRunes(content, 5000),
		"DUE_AT":     classFmt(due.Time),
		"FULL_SCORE": classClamp(req.FullScore, 1, 1000, 100),
		"CREATED_BY": teacherId,
		"CREATED_AT": classFmt(now),
		"DELETED":    0,
	}).InsertAndGetId()
	if err != nil {
		return nil, fmt.Errorf("布置作业失败: %w", err)
	}
	hw, err := s.loadHomework(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.homeworkVo(ctx, c, hw, classRoleTeacher, teacherId, now)
}

func (s *ClassService) homeworkVo(ctx context.Context, c *classCourseRow, h *classHomeworkRow, role string, userId int64, now time.Time) (*v1.ClassHomeworkVo, error) {
	vo := &v1.ClassHomeworkVo{
		Id: h.Id, CourseId: h.CourseId, CourseTitle: c.Title, LessonId: h.LessonId,
		Title: h.Title, Content: h.Content, DueTime: classIso(h.Due), FullScore: h.FullScore,
		CreatedAt: classIso(h.CreatedAt), Overdue: !h.Due.IsZero() && now.After(h.Due),
	}
	if h.LessonId > 0 {
		if v, err := g.DB().GetValue(ctx, `SELECT TITLE FROM class_lesson WHERE ID = ?`, h.LessonId); err == nil {
			vo.LessonTitle = v.String()
		}
	}
	if role == classRoleTeacher {
		total, err := g.DB().GetValue(ctx, `SELECT COUNT(1) FROM class_student WHERE COURSE_ID = ?`, h.CourseId)
		if err != nil {
			return nil, fmt.Errorf("统计学员失败: %w", err)
		}
		vo.Total = total.Int()
		// 只数仍在名单里的学员，被移出的人交过的作业不再计入。
		recs, err := g.DB().GetAll(ctx, `SELECT s.GRADED_AT FROM class_submission s
JOIN class_student st ON st.COURSE_ID = ? AND st.USER_ID = s.USER_ID WHERE s.HOMEWORK_ID = ?`, h.CourseId, h.Id)
		if err != nil {
			return nil, fmt.Errorf("统计提交失败: %w", err)
		}
		for _, r := range recs {
			vo.Submitted++
			if r["GRADED_AT"].String() != "" {
				vo.Graded++
			}
		}
		return vo, nil
	}
	rec, err := g.DB().GetOne(ctx, `SELECT SCORE, GRADED_AT FROM class_submission WHERE HOMEWORK_ID = ? AND USER_ID = ?`, h.Id, userId)
	if err != nil {
		return nil, fmt.Errorf("查询我的提交失败: %w", err)
	}
	switch {
	case rec.IsEmpty():
		vo.MyStatus = "none"
	case rec["GRADED_AT"].String() != "":
		vo.MyStatus = "graded"
		sc := rec["SCORE"].Int()
		vo.MyScore = &sc
	default:
		vo.MyStatus = "submitted"
	}
	return vo, nil
}

func (s *ClassService) homeworkList(ctx context.Context, c *classCourseRow, role string, userId int64, now time.Time) ([]v1.ClassHomeworkVo, error) {
	recs, err := g.DB().GetAll(ctx, `SELECT * FROM class_homework WHERE COURSE_ID = ? AND DELETED = 0 ORDER BY ID DESC`, c.Id)
	if err != nil {
		return nil, fmt.Errorf("查询作业失败: %w", err)
	}
	out := make([]v1.ClassHomeworkVo, 0, len(recs))
	for _, r := range recs {
		vo, err := s.homeworkVo(ctx, c, homeworkFromRecord(r), role, userId, now)
		if err != nil {
			return nil, err
		}
		out = append(out, *vo)
	}
	return out, nil
}

// HomeworkDetail 老师：全员提交情况；学员：只有自己的那一份。
func (s *ClassService) HomeworkDetail(ctx context.Context, userId, homeworkId int64) (*v1.ClassHomeworkDetailRes, error) {
	h, err := s.loadHomework(ctx, homeworkId)
	if err != nil {
		return nil, err
	}
	c, role, err := s.requireCourse(ctx, h.CourseId, userId, false)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	vo, err := s.homeworkVo(ctx, c, h, role, userId, now)
	if err != nil {
		return nil, err
	}

	var ids []int64
	if role == classRoleTeacher {
		if ids, err = s.studentIds(ctx, c.Id); err != nil {
			return nil, err
		}
	} else {
		ids = []int64{userId}
	}
	briefs := s.userBriefs(ctx, ids)
	recs, err := g.DB().GetAll(ctx, `SELECT * FROM class_submission WHERE HOMEWORK_ID = ?`, h.Id)
	if err != nil {
		return nil, fmt.Errorf("查询提交失败: %w", err)
	}
	byUser := map[int64]gdb.Record{}
	for _, r := range recs {
		byUser[r["USER_ID"].Int64()] = r
	}
	subs := make([]v1.ClassSubmissionVo, 0, len(ids))
	for _, id := range ids {
		sub := v1.ClassSubmissionVo{UserId: id, DisplayName: briefs[id].label(id), Status: "none"}
		if r, ok := byUser[id]; ok {
			sub.Content = r["CONTENT"].String()
			sub.SubmittedAt = classIso(classParse(r["SUBMITTED_AT"].String()))
			sub.Late = r["LATE"].Int() == 1
			sub.Comment = r["TEACHER_COMMENT"].String()
			sub.Status = "submitted"
			if gr := r["GRADED_AT"].String(); gr != "" {
				sub.Status = "graded"
				sub.GradedAt = classIso(classParse(gr))
				sc := r["SCORE"].Int()
				sub.Score = &sc
			}
		}
		subs = append(subs, sub)
	}
	return &v1.ClassHomeworkDetailRes{Homework: *vo, Role: role, Submissions: subs}, nil
}

func (s *ClassService) DeleteHomework(ctx context.Context, teacherId, homeworkId int64) error {
	h, err := s.loadHomework(ctx, homeworkId)
	if err != nil {
		return err
	}
	if _, _, err := s.requireCourse(ctx, h.CourseId, teacherId, true); err != nil {
		return err
	}
	_, err = g.DB().Exec(ctx, `UPDATE class_homework SET DELETED = 1 WHERE ID = ?`, h.Id)
	return err
}

// SubmitHomework 学员交作业。截止后仍可补交（标记迟交）；老师批改后不能再改。
func (s *ClassService) SubmitHomework(ctx context.Context, userId, homeworkId int64, content string) error {
	h, err := s.loadHomework(ctx, homeworkId)
	if err != nil {
		return err
	}
	_, role, err := s.requireCourse(ctx, h.CourseId, userId, false)
	if err != nil {
		return err
	}
	if role != classRoleStudent {
		return errs.Bizf("老师不需要交作业")
	}
	content = strings.TrimSpace(content)
	if content == "" {
		return errs.Bizf("请填写作业内容")
	}
	graded, err := g.DB().GetValue(ctx, `SELECT GRADED_AT FROM class_submission WHERE HOMEWORK_ID = ? AND USER_ID = ?`, h.Id, userId)
	if err != nil {
		return fmt.Errorf("查询提交失败: %w", err)
	}
	if graded.String() != "" {
		return errs.Bizf("作业已经批改，不能再修改")
	}
	now := time.Now()
	late := 0
	if !h.Due.IsZero() && now.After(h.Due) {
		late = 1
	}
	_, err = g.DB().Exec(ctx, `INSERT INTO class_submission (HOMEWORK_ID, USER_ID, CONTENT, SUBMITTED_AT, LATE, SCORE, TEACHER_COMMENT, GRADED_AT)
VALUES (?, ?, ?, ?, ?, 0, '', '')
ON CONFLICT(HOMEWORK_ID, USER_ID) DO UPDATE SET CONTENT = excluded.CONTENT, SUBMITTED_AT = excluded.SUBMITTED_AT, LATE = excluded.LATE`,
		h.Id, userId, truncRunes(content, 5000), classFmt(now), late)
	if err != nil {
		return fmt.Errorf("提交作业失败: %w", err)
	}
	return nil
}

// GradeHomework 老师打分 + 评语。
func (s *ClassService) GradeHomework(ctx context.Context, teacherId, homeworkId, studentId int64, score int, comment string) error {
	h, err := s.loadHomework(ctx, homeworkId)
	if err != nil {
		return err
	}
	if _, _, err := s.requireCourse(ctx, h.CourseId, teacherId, true); err != nil {
		return err
	}
	if score < 0 || score > h.FullScore {
		return errs.Bizf("分数必须在 0 到 %d 之间", h.FullScore)
	}
	n, err := g.DB().GetValue(ctx, `SELECT COUNT(1) FROM class_submission WHERE HOMEWORK_ID = ? AND USER_ID = ?`, h.Id, studentId)
	if err != nil {
		return fmt.Errorf("查询提交失败: %w", err)
	}
	if n.Int() == 0 {
		return errs.Bizf("这位学员还没有提交作业")
	}
	_, err = g.DB().Exec(ctx, `UPDATE class_submission SET SCORE = ?, TEACHER_COMMENT = ?, GRADED_AT = ? WHERE HOMEWORK_ID = ? AND USER_ID = ?`,
		score, truncRunes(comment, 500), classFmt(time.Now()), h.Id, studentId)
	return err
}

// ---------- 提醒 ----------

// Reminders 当前该提醒我的事项。纯读取、无副作用；前端按 Key 去重，所以每次轮询返回全集即可。
func (s *ClassService) Reminders(ctx context.Context, userId int64) ([]v1.ClassReminderVo, error) {
	return s.remindersAt(ctx, userId, time.Now())
}

func (s *ClassService) remindersAt(ctx context.Context, userId int64, now time.Time) ([]v1.ClassReminderVo, error) {
	out := make([]v1.ClassReminderVo, 0)

	recs, err := g.DB().GetAll(ctx, lessonSelect+`WHERE c.STATUS = 'active' AND l.CANCELED = 0
AND (c.TEACHER_ID = ? OR c.ID IN (SELECT COURSE_ID FROM class_student WHERE USER_ID = ?))
AND l.END_AT >= ? AND l.START_AT <= ?
ORDER BY l.START_AT`, userId, userId, classFmt(now.Add(-6*time.Hour)), classFmt(now.Add(3*time.Hour)))
	if err != nil {
		return nil, fmt.Errorf("查询课节提醒失败: %w", err)
	}
	rows := make([]*classLessonRow, 0, len(recs))
	for _, r := range recs {
		rows = append(rows, lessonFromRecord(r))
	}
	mine := map[int64]string{}
	if len(rows) > 0 {
		ids := make([]int64, 0, len(rows))
		for _, l := range rows {
			ids = append(ids, l.Id)
		}
		cks, err := g.DB().GetAll(ctx,
			`SELECT LESSON_ID, STATUS FROM class_checkin WHERE USER_ID = ? AND LESSON_ID IN (`+placeholders(len(ids))+`)`,
			append([]interface{}{userId}, int64Args(ids)...)...)
		if err != nil {
			return nil, fmt.Errorf("查询签到失败: %w", err)
		}
		for _, r := range cks {
			mine[r["LESSON_ID"].Int64()] = r["STATUS"].String()
		}
	}

	for _, l := range rows {
		role := l.roleOf(userId)
		state := lessonState(l.Canceled, l.MeetingStatus, l.Start, l.End, now)
		base := v1.ClassReminderVo{LessonId: l.Id, MeetingId: l.AppointmentId, CourseId: l.CourseId}
		switch state {
		case "upcoming":
			until := l.Start.Sub(now)
			if until > 0 && until <= time.Duration(l.RemindMin)*time.Minute {
				mins := int((until + time.Minute - 1) / time.Minute)
				r := base
				r.Key, r.Kind = fmt.Sprintf("ls:%d", l.Id), "lesson_start"
				r.Title = "即将上课 · " + l.CourseTitle
				if role == classRoleTeacher {
					r.Message = fmt.Sprintf("「%s」将在 %d 分钟后开始，请提前进入课堂做好准备", l.Title, mins)
				} else {
					r.Message = fmt.Sprintf("「%s」将在 %d 分钟后开始，请准时进入课堂", l.Title, mins)
				}
				out = append(out, r)
			}
		case "live":
			if role == classRoleStudent {
				r := base
				r.Key, r.Kind = fmt.Sprintf("ll:%d", l.Id), "lesson_live"
				r.Title = "老师已开课 · " + l.CourseTitle
				r.Message = fmt.Sprintf("「%s」正在上课，点击进入课堂", l.Title)
				out = append(out, r)
			}
			if left := l.End.Sub(now); left > 0 && left <= time.Duration(l.EndRemindMin)*time.Minute {
				mins := int((left + time.Minute - 1) / time.Minute)
				r := base
				r.Key, r.Kind = fmt.Sprintf("le:%d", l.Id), "lesson_end"
				r.Title = "即将下课 · " + l.CourseTitle
				r.Message = fmt.Sprintf("距离「%s」下课还有约 %d 分钟，请留意总结与作业布置", l.Title, mins)
				out = append(out, r)
			}
			if role == classRoleStudent && l.checkinOpen(now) {
				if st := mine[l.Id]; st != classCheckinPresent && st != classCheckinLate {
					r := base
					r.Key, r.Kind = fmt.Sprintf("ck:%d:%d", l.Id, l.CheckinUntil.Unix()), "checkin_open"
					r.Title = "老师发起了签到 · " + l.CourseTitle
					r.Message = "请在签到结束前完成签到"
					out = append(out, r)
				}
			}
		}
	}

	if hw, err := s.homeworkReminders(ctx, userId, now); err != nil {
		return nil, err
	} else {
		out = append(out, hw...)
	}
	return out, nil
}

func (s *ClassService) homeworkReminders(ctx context.Context, userId int64, now time.Time) ([]v1.ClassReminderVo, error) {
	out := make([]v1.ClassReminderVo, 0)
	recs, err := g.DB().GetAll(ctx, `SELECT h.ID, h.COURSE_ID, h.TITLE, h.DUE_AT, h.CREATED_AT, c.TITLE AS COURSE_TITLE,
	s.USER_ID AS SUB_USER, s.GRADED_AT AS SUB_GRADED, s.SCORE AS SUB_SCORE
FROM class_homework h
JOIN class_course c ON c.ID = h.COURSE_ID AND c.STATUS = 'active'
JOIN class_student st ON st.COURSE_ID = h.COURSE_ID AND st.USER_ID = ?
LEFT JOIN class_submission s ON s.HOMEWORK_ID = h.ID AND s.USER_ID = ?
WHERE h.DELETED = 0 AND (h.CREATED_AT >= ? OR h.DUE_AT >= ? OR s.GRADED_AT >= ?)
ORDER BY h.ID DESC LIMIT 50`, userId, userId,
		classFmt(now.Add(-72*time.Hour)), classFmt(now), classFmt(now.Add(-72*time.Hour)))
	if err != nil {
		return nil, fmt.Errorf("查询作业提醒失败: %w", err)
	}
	for _, r := range recs {
		id, courseId := r["ID"].Int64(), r["COURSE_ID"].Int64()
		title, course := r["TITLE"].String(), r["COURSE_TITLE"].String()
		due, created := classParse(r["DUE_AT"].String()), classParse(r["CREATED_AT"].String())
		submitted := r["SUB_USER"].Int64() > 0
		graded := r["SUB_GRADED"].String()
		base := v1.ClassReminderVo{CourseId: courseId, HomeworkId: id}
		if !submitted {
			if !created.Before(now.Add(-72 * time.Hour)) {
				x := base
				x.Key, x.Kind = fmt.Sprintf("hn:%d", id), "homework_new"
				x.Title = "新作业 · " + course
				x.Message = fmt.Sprintf("「%s」，截止 %s", title, due.Format("01-02 15:04"))
				out = append(out, x)
			}
			if left := due.Sub(now); left > 0 && left <= 24*time.Hour {
				x := base
				x.Key, x.Kind = fmt.Sprintf("hd:%d", id), "homework_due"
				x.Title = "作业即将截止 · " + course
				x.Message = fmt.Sprintf("「%s」将在 %s 截止，你还没有提交", title, due.Format("01-02 15:04"))
				out = append(out, x)
			}
		}
		if graded != "" {
			x := base
			x.Key, x.Kind = fmt.Sprintf("hg:%d", id), "homework_graded"
			x.Title = "作业已批改 · " + course
			x.Message = fmt.Sprintf("「%s」得分 %d，点击查看评语", title, r["SUB_SCORE"].Int())
			out = append(out, x)
		}
	}
	return out, nil
}
