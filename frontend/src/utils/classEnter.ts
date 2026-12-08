import type { Router } from 'vue-router'
import { ElMessage } from 'element-plus'
import { precheckMeeting } from '@/api/meeting'
import type { ClassLessonVo } from '@/api/classroom'
import { useMeetingStore } from '@/store/meeting'
import { guardSingleActiveMeeting } from '@/utils/startMeeting'

/**
 * 进入课节对应的会议（课表、课程详情、提醒点击共用）。
 * 课节背后的会议一定是本系统预约的，所以直接按 id 走过渡页；
 * 先做一次预检，避免用户走到过渡页才发现这堂课已被取消或会议已结束。
 */
export async function enterLesson(router: Router, l: Pick<ClassLessonVo, 'meetingId' | 'meetingNo' | 'state'>) {
  if (l.state === 'canceled') {
    ElMessage.warning('这节课已取消')
    return
  }
  const store = useMeetingStore()
  if (store.inMeeting && String(store.meetingId) === String(l.meetingId)) {
    await router.push(`/meeting/${l.meetingId}`)
    return
  }
  if (store.inMeeting && !(await guardSingleActiveMeeting(router))) return
  if (l.meetingNo) {
    try {
      const res = await precheckMeeting(l.meetingNo)
      if (res.data && !res.data.joinable) {
        ElMessage.error(res.data.message || '这节课现在不能加入')
        return
      }
    } catch {
      return
    }
  }
  await router.push(`/meeting/pre/${l.meetingId}`)
}
