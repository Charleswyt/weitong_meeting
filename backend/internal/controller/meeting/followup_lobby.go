package meeting

import (
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	v1 "cloud-conference-backend/api/v1"
	"cloud-conference-backend/internal/errs"
	"cloud-conference-backend/internal/response"
	"cloud-conference-backend/internal/service"
	"cloud-conference-backend/internal/session"
	"cloud-conference-backend/internal/websocket"
)

// LobbyDecide 主持人放行或拒绝等候室里的人。
func (c *Controller) LobbyDecide(r *ghttp.Request) {
	var req v1.MeetingLobbyDecisionReq
	if err := r.Parse(&req); err != nil {
		response.FailValidate(r, err)
		return
	}
	action := strings.ToLower(strings.TrimSpace(req.Action))
	if action == "" {
		action = strings.ToLower(r.Get("action").String())
	}
	if action != "admit" && action != "reject" {
		response.Fail(r, "action 只能是 admit 或 reject")
		return
	}
	if _, ok := c.requireHostControl(r, req.Id); !ok {
		return
	}
	if req.UserId == 0 {
		response.Fail(r, "请指定等候成员")
		return
	}
	var entries []websocket.LobbyEntry
	switch action {
	case "admit":
		if err := service.EnsureInterviewCanAdmit(r.Context(), req.UserId); err != nil {
			if msg := errs.BizMessage(err); msg != "" {
				response.Fail(r, msg)
				return
			}
			response.Fail(r, "可开会次数已用完，无法再次放行")
			return
		}
		var wasWaiting bool
		entries, wasWaiting = websocket.DefaultHub.AdmitLobby(req.Id, req.UserId)
		// 放行只发本轮通行证；开会次数改到首次成功入会再扣。
		if wasWaiting {
			service.MarkInterviewSessionAdmitted(r.Context(), req.UserId)
		}
	default:
		entries, _ = websocket.DefaultHub.RejectLobby(req.Id, req.UserId)
		// 拒绝/清场结束本轮，下次需重新等候点名（才能消耗第 2、3 次配额）。
		service.ClearInterviewJoinSession(r.Context(), req.UserId)
	}
	response.Ok(r, g.Map{"entries": entries, "action": action, "userId": req.UserId})
}

func (c *Controller) allowFollowups(r *ghttp.Request, appointmentId int64) bool {
	if !session.IsManaged(appointmentId) {
		response.Fail(r, "只有本系统预约的会议支持会后跟进")
		return false
	}
	ctx := r.Context()
	allowed, err := service.CanAccessFollowups(ctx, appointmentId, service.GetUserIdFromCtx(ctx))
	if err != nil {
		response.FailSystem(r, "读取会议失败", err)
		return false
	}
	if !allowed {
		response.Fail(r, "会议不存在")
	}
	return allowed
}

func (c *Controller) ListFollowups(r *ghttp.Request) {
	appointmentId := r.Get("id").Int64()
	if !c.allowFollowups(r, appointmentId) {
		return
	}
	items, err := service.ListFollowups(r.Context(), appointmentId)
	if err != nil {
		response.FailSystem(r, "读取跟进失败", err)
		return
	}
	response.Ok(r, followupVos(items, appointmentId))
}

func (c *Controller) SyncFollowups(r *ghttp.Request) {
	var req v1.MeetingFollowupSyncReq
	if err := r.Parse(&req); err != nil {
		response.FailValidate(r, err)
		return
	}
	appointmentId := req.Id
	if !c.allowFollowups(r, appointmentId) {
		return
	}
	items := make([]service.FollowupItem, 0, len(req.Items))
	for _, it := range req.Items {
		items = append(items, service.FollowupItem{
			Id: it.Id, Kind: it.Kind, Owner: it.Owner, Matter: it.Matter, Due: it.Due,
		})
	}
	if err := service.SyncFollowups(r.Context(), appointmentId, items); err != nil {
		response.FailSystem(r, "保存跟进失败", err)
		return
	}
	saved, err := service.ListFollowups(r.Context(), appointmentId)
	if err != nil {
		response.FailSystem(r, "读取跟进失败", err)
		return
	}
	response.Ok(r, followupVos(saved, appointmentId))
}

func (c *Controller) FollowupDone(r *ghttp.Request) {
	var req v1.MeetingFollowupDoneReq
	if err := r.Parse(&req); err != nil {
		response.FailValidate(r, err)
		return
	}
	if req.FollowupId == "" {
		req.FollowupId = r.Get("followupId").String()
	}
	appointmentId := req.Id
	if !c.allowFollowups(r, appointmentId) {
		return
	}
	if err := service.SetFollowupDone(r.Context(), appointmentId, req.FollowupId, req.Done); err != nil {
		response.FailSystem(r, "更新跟进状态失败", err)
		return
	}
	response.OkWithMessage(r, "已更新")
}

func (c *Controller) FollowupRemind(r *ghttp.Request) {
	var req v1.MeetingFollowupRemindReq
	if err := r.Parse(&req); err != nil {
		response.FailValidate(r, err)
		return
	}
	if req.FollowupId == "" {
		req.FollowupId = r.Get("followupId").String()
	}
	appointmentId := req.Id
	if !c.allowFollowups(r, appointmentId) {
		return
	}
	if err := service.SetFollowupRemind(r.Context(), appointmentId, req.FollowupId, req.RemindAt); err != nil {
		response.FailSystem(r, "设置提醒失败", err)
		return
	}
	response.OkWithMessage(r, "已设置提醒")
}

func (c *Controller) DueFollowups(r *ghttp.Request) {
	userId := service.GetUserIdFromCtx(r.Context())
	items, err := service.DueFollowups(r.Context(), userId)
	if err != nil {
		response.FailSystem(r, "读取提醒失败", err)
		return
	}
	rows := make([]v1.MeetingFollowupVo, 0, len(items))
	for _, it := range items {
		vo := followupVo(it.FollowupItem, it.MeetingId)
		vo.Title = it.Title
		rows = append(rows, vo)
	}
	response.Ok(r, rows)
}

func followupVo(it service.FollowupItem, meetingId int64) v1.MeetingFollowupVo {
	return v1.MeetingFollowupVo{
		Id: it.Id, Kind: it.Kind, Owner: it.Owner, Matter: it.Matter, Due: it.Due,
		Done: it.Done, RemindAt: it.RemindAt, MeetingId: meetingId,
	}
}

func followupVos(items []service.FollowupItem, meetingId int64) []v1.MeetingFollowupVo {
	rows := make([]v1.MeetingFollowupVo, 0, len(items))
	for _, it := range items {
		rows = append(rows, followupVo(it, meetingId))
	}
	return rows
}
