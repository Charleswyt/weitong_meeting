package meeting

import (
	"github.com/gogf/gf/v2/net/ghttp"

	v1 "cloud-conference-backend/api/v1"
	"cloud-conference-backend/internal/errs"
	"cloud-conference-backend/internal/response"
	"cloud-conference-backend/internal/service"
	"cloud-conference-backend/internal/session"
	"cloud-conference-backend/internal/websocket"
)

// InterviewQueue 主持人查看本场面试排队。
func (c *Controller) InterviewQueue(r *ghttp.Request) {
	var req v1.InterviewQueueReq
	if err := r.Parse(&req); err != nil {
		response.FailValidate(r, err)
		return
	}
	if !session.IsManaged(req.Id) {
		response.Fail(r, "只有本系统预约的面试支持排队管理")
		return
	}
	if _, ok := c.requireHostControl(r, req.Id); !ok {
		return
	}
	res, err := service.ListInterviewQueue(r.Context(), req.Id)
	if err != nil {
		if msg := errs.BizMessage(err); msg != "" {
			response.Fail(r, msg)
			return
		}
		response.FailSystem(r, "读取面试排队失败", err)
		return
	}
	response.Ok(r, res)
}

// UpdateInterviewQueue 主持人调整顺序与每人时长。
func (c *Controller) UpdateInterviewQueue(r *ghttp.Request) {
	var req v1.InterviewQueueUpdateReq
	if err := r.Parse(&req); err != nil {
		response.FailValidate(r, err)
		return
	}
	if !session.IsManaged(req.Id) {
		response.Fail(r, "只有本系统预约的面试支持排队管理")
		return
	}
	if _, ok := c.requireHostControl(r, req.Id); !ok {
		return
	}
	res, err := service.UpdateInterviewQueue(r.Context(), req.Id, req.Items)
	if err != nil {
		if msg := errs.BizMessage(err); msg != "" {
			response.Fail(r, msg)
			return
		}
		response.FailSystem(r, "更新面试排队失败", err)
		return
	}
	websocket.DefaultHub.BroadcastControl(req.Id, 0, websocket.WsEvent{
		Type: "interview_queue",
		Data: res,
	})
	response.Ok(r, res)
}

// UpdateInterviewRoster 面试修改面板：增删面试者、调整时长与顺序。
func (c *Controller) UpdateInterviewRoster(r *ghttp.Request) {
	var req v1.InterviewRosterUpdateReq
	if err := r.Parse(&req); err != nil {
		response.FailValidate(r, err)
		return
	}
	if !session.IsManaged(req.Id) {
		response.Fail(r, "只有本系统预约的面试支持修改")
		return
	}
	if _, ok := c.requireHostControl(r, req.Id); !ok {
		return
	}
	res, err := service.UpdateInterviewRoster(r.Context(), req.Id, &req)
	if err != nil {
		if msg := errs.BizMessage(err); msg != "" {
			response.Fail(r, msg)
			return
		}
		response.FailSystem(r, "修改面试失败", err)
		return
	}
	response.Ok(r, res)
}
