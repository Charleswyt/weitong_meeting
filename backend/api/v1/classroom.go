package v1

import "github.com/gogf/gf/v2/frame/g"

// ============ 培训课堂 ============
//
// 一门课（course）由老师建立，下面挂若干课节（lesson），每个课节背后是一场预约会议
// （launchKind=class），所以入会、录制、白板等全部复用会议能力。
// 学员名单、签到、作业都是课堂自己的数据，权限一律按「课程老师 / 课程学员」判定。

// ClassLessonInput 创建课节时的一行：开始时间 + 时长，标题可空（空则自动取「课程名 · 第 N 节」）。
type ClassLessonInput struct {
	Title           string `json:"title"`
	StartTime       string `json:"startTime"`
	DurationMinutes int    `json:"durationMinutes"`
}

// ClassCourseCreateReq 新建课程（可同时排课）。
type ClassCourseCreateReq struct {
	g.Meta       `path:"/classes/courses" method:"post" tags:"培训课堂"`
	Title        string             `v:"required|length:1,64" json:"title"`
	Description  string             `v:"length:0,1000" json:"description"`
	StudentIds   []int64            `json:"studentIds"`
	RemindMin    int                `json:"remindMin"`
	EndRemindMin int                `json:"endRemindMin"`
	LateMin      int                `json:"lateMin"`
	CloudRecord  bool               `json:"cloudRecord"`
	Lessons      []ClassLessonInput `json:"lessons"`
}

// ClassCourseUpdateReq 修改课程基本信息与提醒规则。
type ClassCourseUpdateReq struct {
	g.Meta       `path:"/classes/courses/{id}" method:"put" tags:"培训课堂"`
	Id           int64  `json:"id"`
	Title        string `v:"required|length:1,64" json:"title"`
	Description  string `v:"length:0,1000" json:"description"`
	RemindMin    int    `json:"remindMin"`
	EndRemindMin int    `json:"endRemindMin"`
	LateMin      int    `json:"lateMin"`
}

type ClassCourseIdReq struct {
	g.Meta `path:"/classes/courses/{id}" method:"get" tags:"培训课堂"`
	Id     int64 `json:"id"`
}

type ClassStudentsAddReq struct {
	g.Meta     `path:"/classes/courses/{id}/students" method:"post" tags:"培训课堂"`
	Id         int64   `json:"id"`
	StudentIds []int64 `v:"required" json:"studentIds"`
}

type ClassStudentRemoveReq struct {
	g.Meta `path:"/classes/courses/{id}/students/{userId}" method:"delete" tags:"培训课堂"`
	Id     int64 `json:"id"`
	UserId int64 `json:"userId"`
}

type ClassLessonsAddReq struct {
	g.Meta      `path:"/classes/courses/{id}/lessons" method:"post" tags:"培训课堂"`
	Id          int64              `json:"id"`
	CloudRecord bool               `json:"cloudRecord"`
	Lessons     []ClassLessonInput `v:"required" json:"lessons"`
}

type ClassLessonIdReq struct {
	g.Meta `path:"/classes/lessons/{id}" method:"get" tags:"培训课堂"`
	Id     int64 `json:"id"`
}

type ClassLessonUpdateReq struct {
	g.Meta          `path:"/classes/lessons/{id}" method:"put" tags:"培训课堂"`
	Id              int64  `json:"id"`
	Title           string `json:"title"`
	StartTime       string `v:"required" json:"startTime"`
	DurationMinutes int    `json:"durationMinutes"`
}

type ClassScheduleReq struct {
	g.Meta `path:"/classes/schedule" method:"get" tags:"培训课堂"`
	From   string `json:"from"`
	To     string `json:"to"`
}

type ClassCheckinOpenReq struct {
	g.Meta  `path:"/classes/lessons/{id}/checkin/open" method:"post" tags:"培训课堂"`
	Id      int64 `json:"id"`
	Minutes int   `json:"minutes"`
}

type ClassCheckinMarkReq struct {
	g.Meta `path:"/classes/lessons/{id}/checkin/{userId}" method:"put" tags:"培训课堂"`
	Id     int64  `json:"id"`
	UserId int64  `json:"userId"`
	Status string `v:"required" json:"status"`
}

type ClassHomeworkPublishReq struct {
	g.Meta    `path:"/classes/courses/{id}/homework" method:"post" tags:"培训课堂"`
	Id        int64  `json:"id"`
	LessonId  int64  `json:"lessonId"`
	Title     string `v:"required|length:1,100" json:"title"`
	Content   string `v:"required|length:1,5000" json:"content"`
	DueTime   string `v:"required" json:"dueTime"`
	FullScore int    `json:"fullScore"`
}

type ClassHomeworkIdReq struct {
	g.Meta `path:"/classes/homework/{id}" method:"get" tags:"培训课堂"`
	Id     int64 `json:"id"`
}

type ClassHomeworkSubmitReq struct {
	g.Meta  `path:"/classes/homework/{id}/submit" method:"post" tags:"培训课堂"`
	Id      int64  `json:"id"`
	Content string `v:"required|length:1,5000" json:"content"`
}

type ClassHomeworkGradeReq struct {
	g.Meta  `path:"/classes/homework/{id}/grade/{userId}" method:"put" tags:"培训课堂"`
	Id      int64  `json:"id"`
	UserId  int64  `json:"userId"`
	Score   int    `json:"score"`
	Comment string `v:"length:0,500" json:"comment"`
}

// ---- 响应 ----

type ClassLessonVo struct {
	Id              int64  `json:"id"`
	CourseId        int64  `json:"courseId"`
	CourseTitle     string `json:"courseTitle"`
	Title           string `json:"title"`
	MeetingId       int64  `json:"meetingId"`
	MeetingNo       string `json:"meetingNo"`
	StartTime       string `json:"startTime"`
	EndTime         string `json:"endTime"`
	DurationMinutes int    `json:"durationMinutes"`
	// State：upcoming 未开始 / live 上课中 / finished 已结束 / canceled 已取消。
	State string `json:"state"`
	// Role：当前用户在这门课里是 teacher 还是 student。
	Role         string `json:"role"`
	CheckinOpen  bool   `json:"checkinOpen"`
	CheckinUntil string `json:"checkinUntil,omitempty"`
	// MyCheckin 学员视角：present / late / leave / absent；空串表示还没签。
	MyCheckin string `json:"myCheckin,omitempty"`
	// 老师视角的出勤统计。
	Total   int `json:"total"`
	Present int `json:"present"`
	Late    int `json:"late"`
	Leave   int `json:"leave"`
}

type ClassStudentVo struct {
	UserId      int64  `json:"userId"`
	DisplayName string `json:"displayName"`
	Username    string `json:"username"`
	Avatar      string `json:"avatar,omitempty"`
}

type ClassCheckinRowVo struct {
	UserId      int64  `json:"userId"`
	DisplayName string `json:"displayName"`
	// Status：present / late / leave / absent（没有记录按 absent 显示）。
	Status    string `json:"status"`
	CheckedAt string `json:"checkedAt,omitempty"`
}

type ClassLessonDetailRes struct {
	Lesson   ClassLessonVo       `json:"lesson"`
	Checkins []ClassCheckinRowVo `json:"checkins"`
}

type ClassHomeworkVo struct {
	Id          int64  `json:"id"`
	CourseId    int64  `json:"courseId"`
	CourseTitle string `json:"courseTitle"`
	LessonId    int64  `json:"lessonId"`
	LessonTitle string `json:"lessonTitle,omitempty"`
	Title       string `json:"title"`
	Content     string `json:"content"`
	DueTime     string `json:"dueTime"`
	FullScore   int    `json:"fullScore"`
	CreatedAt   string `json:"createdAt"`
	Overdue     bool   `json:"overdue"`
	// 老师视角：已交 / 总人数 / 已批改。
	Submitted int `json:"submitted"`
	Total     int `json:"total"`
	Graded    int `json:"graded"`
	// 学员视角：我的提交状态（none / submitted / graded）。
	MyStatus string `json:"myStatus,omitempty"`
	MyScore  *int   `json:"myScore,omitempty"`
}

type ClassSubmissionVo struct {
	UserId      int64  `json:"userId"`
	DisplayName string `json:"displayName"`
	Content     string `json:"content"`
	SubmittedAt string `json:"submittedAt,omitempty"`
	Late        bool   `json:"late"`
	Score       *int   `json:"score,omitempty"`
	Comment     string `json:"comment,omitempty"`
	GradedAt    string `json:"gradedAt,omitempty"`
	// Status：none 未交 / submitted 待批改 / graded 已批改。
	Status string `json:"status"`
}

type ClassHomeworkDetailRes struct {
	Homework    ClassHomeworkVo     `json:"homework"`
	Role        string              `json:"role"`
	Submissions []ClassSubmissionVo `json:"submissions"`
}

type ClassCourseVo struct {
	Id              int64          `json:"id"`
	Title           string         `json:"title"`
	Description     string         `json:"description"`
	TeacherId       int64          `json:"teacherId"`
	TeacherName     string         `json:"teacherName"`
	Role            string         `json:"role"`
	Status          string         `json:"status"`
	RemindMin       int            `json:"remindMin"`
	EndRemindMin    int            `json:"endRemindMin"`
	LateMin         int            `json:"lateMin"`
	StudentCount    int            `json:"studentCount"`
	LessonCount     int            `json:"lessonCount"`
	FinishedLessons int            `json:"finishedLessons"`
	NextLesson      *ClassLessonVo `json:"nextLesson,omitempty"`
	// PendingHomework：老师 = 待批改份数，学员 = 还没交的作业数。
	PendingHomework int    `json:"pendingHomework"`
	CreatedAt       string `json:"createdAt"`
}

type ClassCourseDetailRes struct {
	Course   ClassCourseVo     `json:"course"`
	Students []ClassStudentVo  `json:"students"`
	Lessons  []ClassLessonVo   `json:"lessons"`
	Homework []ClassHomeworkVo `json:"homework"`
}

type ClassCourseCreateRes struct {
	Course  ClassCourseVo   `json:"course"`
	Failed  []string        `json:"failed,omitempty"`
	Lessons []ClassLessonVo `json:"lessons"`
}

type ClassLessonsAddRes struct {
	Lessons []ClassLessonVo `json:"lessons"`
	Failed  []string        `json:"failed,omitempty"`
}

// ClassContextRes 会中页用：这场会是不是课堂、我是什么角色、签到开着没有。
type ClassContextRes struct {
	IsClass         bool           `json:"isClass"`
	Role            string         `json:"role,omitempty"`
	Lesson          *ClassLessonVo `json:"lesson,omitempty"`
	PendingHomework int            `json:"pendingHomework"`
	RemindMin       int            `json:"remindMin"`
	EndRemindMin    int            `json:"endRemindMin"`
}

// ClassReminderVo 一条待弹的提醒；Key 稳定，前端据此去重。
type ClassReminderVo struct {
	Key     string `json:"key"`
	Kind    string `json:"kind"`
	Title   string `json:"title"`
	Message string `json:"message"`
	// 点开后去哪：lesson 带 meetingId，homework 带 courseId。
	LessonId   int64 `json:"lessonId,omitempty"`
	MeetingId  int64 `json:"meetingId,omitempty"`
	CourseId   int64 `json:"courseId,omitempty"`
	HomeworkId int64 `json:"homeworkId,omitempty"`
}
