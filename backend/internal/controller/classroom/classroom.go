// Package classroom 培训课堂 HTTP 入口。业务全在 service.ClassService，
// 这里只做取参、取登录人、以及把签到 / 作业事件推给正在上课的会议房间。
package classroom

import (
	"strconv"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"

	v1 "cloud-conference-backend/api/v1"
	"cloud-conference-backend/internal/errs"
	"cloud-conference-backend/internal/response"
	"cloud-conference-backend/internal/service"
	"cloud-conference-backend/internal/websocket"
)

type Controller struct {
	svc  *service.ClassService
	auth *service.AuthService
}

func New(svc *service.ClassService, auth *service.AuthService) *Controller {
	return &Controller{svc: svc, auth: auth}
}

// who 返回登录人 id 与他映射的三方账号（建会 / 取消会议判主持人要用）。
func (c *Controller) who(r *ghttp.Request) (int64, string) {
	userId := service.GetUserIdFromCtx(r.Context())
	account := ""
	if u, err := c.auth.GetMe(r.Context(), userId); err != nil {
		glog.Warningf(r.Context(), "培训课堂取当前用户三方账号失败 user=%d: %v", userId, err)
	} else {
		account = u.ThirdPartyAccount
	}
	return userId, account
}

// push 往课堂所在的会议房间广播一条课堂事件；房间不存在（还没人入会）就是空操作。
func push(meetingId int64, action string, data g.Map) {
	if meetingId <= 0 {
		return
	}
	data["action"] = action
	websocket.DefaultHub.BroadcastControl(meetingId, 0, websocket.WsEvent{Type: "class", Data: data})
}

// ---- 课程 ----

func (c *Controller) ListCourses(r *ghttp.Request) {
	rows, err := c.svc.ListCourses(r.Context(), service.GetUserIdFromCtx(r.Context()))
	if err != nil {
		response.FailSystem(r, "查询课程失败", err)
		return
	}
	response.Ok(r, rows)
}

func (c *Controller) CreateCourse(r *ghttp.Request) {
	var req v1.ClassCourseCreateReq
	if err := r.Parse(&req); err != nil {
		response.FailValidate(r, err)
		return
	}
	userId, account := c.who(r)
	if err := service.RejectInterviewCandidateFeatures(userId); err != nil {
		response.Fail(r, errs.BizMessage(err))
		return
	}
	res, err := c.svc.CreateCourse(r.Context(), userId, account, &req)
	if err != nil {
		response.FailSystem(r, "创建课程失败", err)
		return
	}
	response.Ok(r, res)
}

func (c *Controller) CourseDetail(r *ghttp.Request) {
	var req v1.ClassCourseIdReq
	if err := r.Parse(&req); err != nil {
		response.FailValidate(r, err)
		return
	}
	res, err := c.svc.CourseDetail(r.Context(), service.GetUserIdFromCtx(r.Context()), req.Id)
	if err != nil {
		response.FailSystem(r, "查询课程失败", err)
		return
	}
	response.Ok(r, res)
}

func (c *Controller) UpdateCourse(r *ghttp.Request) {
	var req v1.ClassCourseUpdateReq
	if err := r.Parse(&req); err != nil {
		response.FailValidate(r, err)
		return
	}
	if err := c.svc.UpdateCourse(r.Context(), service.GetUserIdFromCtx(r.Context()), &req); err != nil {
		response.FailSystem(r, "修改课程失败", err)
		return
	}
	response.Ok(r, nil)
}

func (c *Controller) ArchiveCourse(r *ghttp.Request) {
	var req v1.ClassCourseIdReq
	if err := r.Parse(&req); err != nil {
		response.FailValidate(r, err)
		return
	}
	userId, account := c.who(r)
	if err := c.svc.ArchiveCourse(r.Context(), userId, account, req.Id); err != nil {
		response.FailSystem(r, "归档课程失败", err)
		return
	}
	response.Ok(r, nil)
}

func (c *Controller) AddStudents(r *ghttp.Request) {
	var req v1.ClassStudentsAddReq
	if err := r.Parse(&req); err != nil {
		response.FailValidate(r, err)
		return
	}
	if err := c.svc.AddStudents(r.Context(), service.GetUserIdFromCtx(r.Context()), req.Id, req.StudentIds); err != nil {
		response.FailSystem(r, "添加学员失败", err)
		return
	}
	response.Ok(r, nil)
}

func (c *Controller) RemoveStudent(r *ghttp.Request) {
	var req v1.ClassStudentRemoveReq
	if err := r.Parse(&req); err != nil {
		response.FailValidate(r, err)
		return
	}
	if err := c.svc.RemoveStudent(r.Context(), service.GetUserIdFromCtx(r.Context()), req.Id, req.UserId); err != nil {
		response.FailSystem(r, "移除学员失败", err)
		return
	}
	response.Ok(r, nil)
}

// ---- 课节 / 课表 ----

func (c *Controller) AddLessons(r *ghttp.Request) {
	var req v1.ClassLessonsAddReq
	if err := r.Parse(&req); err != nil {
		response.FailValidate(r, err)
		return
	}
	userId, account := c.who(r)
	res, err := c.svc.AddLessons(r.Context(), userId, account, &req)
	if err != nil {
		response.FailSystem(r, "排课失败", err)
		return
	}
	response.Ok(r, res)
}

func (c *Controller) UpdateLesson(r *ghttp.Request) {
	var req v1.ClassLessonUpdateReq
	if err := r.Parse(&req); err != nil {
		response.FailValidate(r, err)
		return
	}
	userId, account := c.who(r)
	res, err := c.svc.UpdateLesson(r.Context(), userId, account, req.Id, v1.ClassLessonInput{
		Title: req.Title, StartTime: req.StartTime, DurationMinutes: req.DurationMinutes,
	})
	if err != nil {
		response.FailSystem(r, "修改课节失败", err)
		return
	}
	response.Ok(r, res)
}

func (c *Controller) CancelLesson(r *ghttp.Request) {
	var req v1.ClassLessonIdReq
	if err := r.Parse(&req); err != nil {
		response.FailValidate(r, err)
		return
	}
	userId, account := c.who(r)
	if err := c.svc.CancelLesson(r.Context(), userId, account, req.Id); err != nil {
		response.FailSystem(r, "取消课节失败", err)
		return
	}
	response.Ok(r, nil)
}

func (c *Controller) LessonDetail(r *ghttp.Request) {
	var req v1.ClassLessonIdReq
	if err := r.Parse(&req); err != nil {
		response.FailValidate(r, err)
		return
	}
	res, err := c.svc.LessonDetail(r.Context(), service.GetUserIdFromCtx(r.Context()), req.Id)
	if err != nil {
		response.FailSystem(r, "查询课节失败", err)
		return
	}
	response.Ok(r, res)
}

func (c *Controller) Schedule(r *ghttp.Request) {
	var req v1.ClassScheduleReq
	if err := r.Parse(&req); err != nil {
		response.FailValidate(r, err)
		return
	}
	rows, err := c.svc.Schedule(r.Context(), service.GetUserIdFromCtx(r.Context()), req.From, req.To)
	if err != nil {
		response.FailSystem(r, "查询课表失败", err)
		return
	}
	response.Ok(r, rows)
}

// ByMeeting 会中页：这场会是不是课堂。
func (c *Controller) ByMeeting(r *ghttp.Request) {
	meetingId, err := strconv.ParseInt(r.Get("meetingId").String(), 10, 64)
	if err != nil {
		response.Ok(r, &v1.ClassContextRes{})
		return
	}
	res, err := c.svc.ContextByMeeting(r.Context(), service.GetUserIdFromCtx(r.Context()), meetingId)
	if err != nil {
		response.FailSystem(r, "查询课堂信息失败", err)
		return
	}
	response.Ok(r, res)
}

// ---- 签到 ----

func (c *Controller) OpenCheckin(r *ghttp.Request) {
	var req v1.ClassCheckinOpenReq
	if err := r.Parse(&req); err != nil {
		response.FailValidate(r, err)
		return
	}
	lesson, err := c.svc.OpenCheckin(r.Context(), service.GetUserIdFromCtx(r.Context()), req.Id, req.Minutes)
	if err != nil {
		response.FailSystem(r, "发起签到失败", err)
		return
	}
	push(lesson.MeetingId, "checkin_open", g.Map{"lessonId": lesson.Id, "until": lesson.CheckinUntil})
	response.Ok(r, lesson)
}

func (c *Controller) CloseCheckin(r *ghttp.Request) {
	var req v1.ClassLessonIdReq
	if err := r.Parse(&req); err != nil {
		response.FailValidate(r, err)
		return
	}
	lesson, err := c.svc.CloseCheckin(r.Context(), service.GetUserIdFromCtx(r.Context()), req.Id)
	if err != nil {
		response.FailSystem(r, "结束签到失败", err)
		return
	}
	push(lesson.MeetingId, "checkin_close", g.Map{"lessonId": lesson.Id})
	response.Ok(r, lesson)
}

func (c *Controller) Checkin(r *ghttp.Request) {
	var req v1.ClassLessonIdReq
	if err := r.Parse(&req); err != nil {
		response.FailValidate(r, err)
		return
	}
	userId := service.GetUserIdFromCtx(r.Context())
	status, err := c.svc.Checkin(r.Context(), userId, req.Id)
	if err != nil {
		response.FailSystem(r, "签到失败", err)
		return
	}
	// 老师那边的出勤面板要实时涨：只发给老师，不打扰全班。
	if meetingId, teacherId, err := c.svc.LessonOwner(r.Context(), req.Id); err == nil && meetingId > 0 {
		data := g.Map{"action": "checkin_update", "lessonId": req.Id, "userId": userId, "status": status}
		websocket.DefaultHub.SendToUser(meetingId, teacherId, websocket.WsEvent{Type: "class", Data: data})
	}
	response.Ok(r, g.Map{"status": status})
}

func (c *Controller) MarkCheckin(r *ghttp.Request) {
	var req v1.ClassCheckinMarkReq
	if err := r.Parse(&req); err != nil {
		response.FailValidate(r, err)
		return
	}
	if err := c.svc.MarkCheckin(r.Context(), service.GetUserIdFromCtx(r.Context()), req.Id, req.UserId, req.Status); err != nil {
		response.FailSystem(r, "修改出勤失败", err)
		return
	}
	response.Ok(r, nil)
}

// ---- 作业 ----

func (c *Controller) PublishHomework(r *ghttp.Request) {
	var req v1.ClassHomeworkPublishReq
	if err := r.Parse(&req); err != nil {
		response.FailValidate(r, err)
		return
	}
	hw, err := c.svc.PublishHomework(r.Context(), service.GetUserIdFromCtx(r.Context()), &req)
	if err != nil {
		response.FailSystem(r, "布置作业失败", err)
		return
	}
	for _, mid := range c.svc.LiveMeetingIds(r.Context(), hw.CourseId) {
		push(mid, "homework_new", g.Map{"homeworkId": hw.Id, "title": hw.Title, "dueTime": hw.DueTime})
	}
	response.Ok(r, hw)
}

func (c *Controller) HomeworkDetail(r *ghttp.Request) {
	var req v1.ClassHomeworkIdReq
	if err := r.Parse(&req); err != nil {
		response.FailValidate(r, err)
		return
	}
	res, err := c.svc.HomeworkDetail(r.Context(), service.GetUserIdFromCtx(r.Context()), req.Id)
	if err != nil {
		response.FailSystem(r, "查询作业失败", err)
		return
	}
	response.Ok(r, res)
}

func (c *Controller) DeleteHomework(r *ghttp.Request) {
	var req v1.ClassHomeworkIdReq
	if err := r.Parse(&req); err != nil {
		response.FailValidate(r, err)
		return
	}
	if err := c.svc.DeleteHomework(r.Context(), service.GetUserIdFromCtx(r.Context()), req.Id); err != nil {
		response.FailSystem(r, "删除作业失败", err)
		return
	}
	response.Ok(r, nil)
}

func (c *Controller) SubmitHomework(r *ghttp.Request) {
	var req v1.ClassHomeworkSubmitReq
	if err := r.Parse(&req); err != nil {
		response.FailValidate(r, err)
		return
	}
	if err := c.svc.SubmitHomework(r.Context(), service.GetUserIdFromCtx(r.Context()), req.Id, req.Content); err != nil {
		response.FailSystem(r, "提交作业失败", err)
		return
	}
	response.Ok(r, nil)
}

func (c *Controller) GradeHomework(r *ghttp.Request) {
	var req v1.ClassHomeworkGradeReq
	if err := r.Parse(&req); err != nil {
		response.FailValidate(r, err)
		return
	}
	if err := c.svc.GradeHomework(r.Context(), service.GetUserIdFromCtx(r.Context()), req.Id, req.UserId, req.Score, req.Comment); err != nil {
		response.FailSystem(r, "批改作业失败", err)
		return
	}
	response.Ok(r, nil)
}

// ---- 提醒 ----

func (c *Controller) Reminders(r *ghttp.Request) {
	rows, err := c.svc.Reminders(r.Context(), service.GetUserIdFromCtx(r.Context()))
	if err != nil {
		response.FailSystem(r, "查询课堂提醒失败", err)
		return
	}
	response.Ok(r, rows)
}
