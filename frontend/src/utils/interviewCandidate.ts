/** 面试工坊候选人：只能进绑定会议室号，其余产品功能不可用。 */

export function interviewMeetingNoOf(
  user?: { interviewMeetingNo?: string | null } | null,
): string {
  return String(user?.interviewMeetingNo || "").replace(/\D/g, "");
}

export function isInterviewCandidate(
  user?: { interviewMeetingNo?: string | null } | null,
): boolean {
  return interviewMeetingNoOf(user).length >= 6;
}
