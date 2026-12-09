package meeting

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"

	"cloud-conference-backend/internal/service"
	"cloud-conference-backend/internal/websocket"
)

// EnforceInterviewSlotTimeouts 扫描「超时且强制退出」的面试者并移出会议室。
func (c *Controller) EnforceInterviewSlotTimeouts(ctx context.Context) int {
	rows := service.ListInterviewForceOverdue(ctx)
	if len(rows) == 0 {
		return 0
	}
	forced := 0
	for _, row := range rows {
		roomKey := c.registry.RoomKey(row.AppointmentId, "")
		if roomKey == 0 {
			roomKey = row.AppointmentId
		}
		sess, ok := c.registry.Session(roomKey, row.UserId)
		if !ok {
			// 人不在会中也清本轮，避免下次还按强制超时卡住。
			service.ClearInterviewJoinSession(ctx, row.UserId)
			continue
		}
		websocket.DefaultHub.SendToUser(roomKey, row.UserId, websocket.WsEvent{
			Type: "kicked",
			Data: g.Map{
				"meetingId": roomKey,
				"reason":    "本轮面试时长已到，系统已将你移出会议室",
			},
		})
		c.stopParticipantPublicationsCtx(ctx, roomKey, sess)
		if err := c.adapter.LeaveMeeting(ctx, sess.ParticipantToken); err != nil && !isAlreadyGoneUpstream(err) {
			glog.Warningf(ctx, "面试超时强制离会失败 user=%d meeting=%d: %v", row.UserId, roomKey, err)
		}
		c.registry.Leave(roomKey, row.UserId)
		service.ClearInterviewJoinSession(ctx, row.UserId)
		forced++
		glog.Infof(ctx, "面试超时强制退出 user=%d name=%s appointment=%d", row.UserId, row.CandidateName, row.AppointmentId)
	}
	return forced
}
