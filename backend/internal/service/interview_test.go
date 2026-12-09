package service

import (
	"regexp"
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/gtime"
)

func TestInterviewUsernameBase(t *testing.T) {
	cases := map[string]string{
		"张三":      "zhangsan",
		"欧阳娜娜":    "ouyangnana",
		"Li Ming": "liming",
		"王5":      "wang5",
		"·":       "mianshi",
	}
	for in, want := range cases {
		if got := interviewUsernameBase(in); got != want {
			t.Errorf("interviewUsernameBase(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestInterviewAccountLoginBlockReasonIgnoresUsedJoins(t *testing.T) {
	row := &interviewAccountRow{
		MaxJoins:  1,
		UsedJoins: 1,
		ExpiresAt: gtime.NewFromTime(time.Now().Add(time.Hour)),
	}
	if got := interviewAccountLoginBlockReason(row, time.Now()); got != "" {
		t.Fatalf("次数用尽不应挡登录，got %q", got)
	}
	row.ExpiresAt = gtime.NewFromTime(time.Now().Add(-time.Minute))
	if got := interviewAccountLoginBlockReason(row, time.Now()); got != "当前账户已经过期" {
		t.Fatalf("过期应挡登录，got %q", got)
	}
}

func TestRejectInterviewCandidateFeatures(t *testing.T) {
	if err := RejectInterviewCandidateFeatures(1); err != nil {
		t.Fatalf("普通用户不应被拒: %v", err)
	}
	if err := RejectInterviewCandidateFeatures(interviewUserIdBase + 1); err == nil {
		t.Fatal("面试账号应被拒")
	}
}

func TestInterviewJoinSessionConstants(t *testing.T) {
	if interviewJoinSessionNone >= interviewJoinSessionAdmitted ||
		interviewJoinSessionAdmitted >= interviewJoinSessionActive {
		t.Fatalf("JOIN_SESSION 序应 None < Admitted < Active")
	}
}

func TestReadableInterviewPassword(t *testing.T) {
	re := regexp.MustCompile(`^[BCDFGHJKMNPRSTWZ][aeiu]([bcdfghjkmnprstwz][aeiu]){2}[2-9]{4}$`)
	for i := 0; i < 200; i++ {
		if p := readableInterviewPassword(); !re.MatchString(p) {
			t.Fatalf("口令 %q 不符合易读规则", p)
		}
	}
}
