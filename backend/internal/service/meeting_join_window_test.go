package service

import (
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/gtime"

	"cloud-conference-backend/internal/consts"
	"cloud-conference-backend/internal/errs"
	"cloud-conference-backend/internal/model/entity"
)

func TestCheckJoinNotTooEarly(t *testing.T) {
	start := time.Date(2026, 12, 8, 15, 0, 0, 0, time.Local)
	m := &entity.MeetingAppointment{
		LaunchKind: "interview",
		Status:     consts.MeetingStatusScheduled,
		StartTime:  gtime.New(start),
	}

	tooEarly := start.Add(-30 * time.Minute)
	if err := CheckJoinNotTooEarly(m, tooEarly); err == nil {
		t.Fatal("距开始还有 30 分钟应拒绝入会")
	} else {
		msg := errs.BizMessage(err)
		if msg == "" {
			t.Fatalf("应返回业务文案, got %v", err)
		}
		if !strings.Contains(msg, "会议尚未开始") || !strings.Contains(msg, "2026-12-08 15:00") {
			t.Fatalf("提示应说明尚未开始并带真实时间, got %q", msg)
		}
		if strings.Contains(msg, "01-02 15:04") {
			t.Fatalf("不能再打出 gtime 字面量 01-02 15:04, got %q", msg)
		}
	}

	withinWindow := start.Add(-10 * time.Minute)
	if err := CheckJoinNotTooEarly(m, withinWindow); err != nil {
		t.Fatalf("提前 10 分钟应允许入会: %v", err)
	}

	afterStart := start.Add(2 * time.Minute)
	if err := CheckJoinNotTooEarly(m, afterStart); err != nil {
		t.Fatalf("开始后应允许入会: %v", err)
	}

	quick := &entity.MeetingAppointment{LaunchKind: "quick", StartTime: gtime.New(start)}
	if err := CheckJoinNotTooEarly(quick, tooEarly); err != nil {
		t.Fatalf("即时会议不受窗口限制: %v", err)
	}
}

func TestShouldMarkRunningOnJoin(t *testing.T) {
	start := time.Date(2026, 12, 8, 15, 0, 0, 0, time.Local)
	m := &entity.MeetingAppointment{
		Status:    consts.MeetingStatusScheduled,
		StartTime: gtime.New(start),
	}
	if ShouldMarkRunningOnJoin(m, start.Add(-5*time.Minute)) {
		t.Fatal("未到开始时间不应标 running")
	}
	if !ShouldMarkRunningOnJoin(m, start) {
		t.Fatal("到点应标 running")
	}
	m.Status = consts.MeetingStatusRunning
	if ShouldMarkRunningOnJoin(m, start) {
		t.Fatal("已经是 running 不必再标")
	}
}
