<template>
  <div class="am-page">
    <!-- 原型顶部栏只有「页签 + 搜索」，预约/快速会议的入口在首页三卡 -->
    <div class="am-topbar">
      <div class="am-tabs" role="tablist">
        <button
          class="am-tab"
          role="tab"
          :class="{ active: activeTab === 'upcoming' }"
          :aria-selected="activeTab === 'upcoming'"
          @click="switchTab('upcoming')"
        >
          待开会议
        </button>
        <button
          class="am-tab"
          role="tab"
          :class="{ active: activeTab === 'history' }"
          :aria-selected="activeTab === 'history'"
          @click="switchTab('history')"
        >
          历史会议
        </button>
        <button
          class="am-tab"
          role="tab"
          :class="{ active: activeTab === 'overview' }"
          :aria-selected="activeTab === 'overview'"
          @click="switchTab('overview')"
        >
          会议概览
        </button>
      </div>
      <div v-if="activeTab !== 'overview'" class="am-search-group">
        <div class="am-search-wrap">
          <i class="am-search-icon ri-search-line" />
          <input
            v-model="keyword"
            class="am-search"
            type="text"
            placeholder="搜索会议主题、发起人或会议号"
            @input="onSearch"
            @keyup.enter="load"
          />
        </div>
        <button class="am-search-btn" @click="load">搜索</button>
      </div>
    </div>
    <div class="am-tab-divider"></div>

    <div class="am-content">
      <MyMeetingOverview v-if="activeTab === 'overview'" />

      <div v-else-if="loading" class="am-loading">
        <div class="am-spinner"></div>
        <span>加载中...</span>
      </div>

      <div v-else-if="groups.length" class="am-panel">
        <div v-for="g in groups" :key="g.label" class="am-group">
          <div class="am-group-head">
            <span class="am-group-label">{{ g.label }}</span>
            <span class="am-group-line"></span>
          </div>
          <div
            v-for="m in g.items"
            :key="`${m.managed ? 'db' : 'up'}-${m.id}`"
            class="am-row"
          >
            <div class="am-row-time">
              <span class="am-time-range"
                >{{ clock(m.startedAt || m.startTime) }} —
                {{ formatTime(meetingEndIso(m)) || "--:--" }}</span
              >
            </div>
            <div class="am-row-info">
              <div class="am-row-title-line">
                <!-- 原型的历史行只有「查看录制」一颗动作按钮，详情入口挂在标题上 -->
                <span
                  class="am-row-title"
                  title="查看会议详情"
                  @click="goDetail(m)"
                  >{{ m.title }}</span
                >
                <span class="am-status-chip" :class="chipClass(m)">
                  <i v-if="isRunning(m)" class="am-chip-dot"></i>
                  <i v-else class="am-chip-icon" :class="chipGlyph(m)" />
                  {{ statusLabel(m.status) }}
                </span>
                <span
                  v-if="m.status === 'ended' && endReasonLabel(m.endReason)"
                  class="am-end-reason"
                  :class="
                    m.endReason === 'abnormal_exit'
                      ? 'is-abnormal'
                      : 'is-normal'
                  "
                  >{{ endReasonLabel(m.endReason) }}</span
                >
              </div>
              <div class="am-row-no">
                <span class="am-no-icon">#</span>
                <span class="am-no-text"
                  >会议号
                  {{ m.meetingNo ? formatMeetingNo(m.meetingNo) : "尚未同步" }}</span
                >
                <span v-if="factLine(m)" class="am-row-facts">{{ factLine(m) }}</span>
              </div>
            </div>
            <div class="am-row-actions">
              <template v-if="isRunning(m)">
                <button
                  v-if="m.meetingNo"
                  class="am-btn-line"
                  @click="handleShare(m)"
                >
                  <i class="am-btn-icon ri-share-forward-line" />分享
                </button>
                <button
                  v-if="m.managed && m.isHost"
                  class="am-btn-line"
                  @click="handleStop(m)"
                >
                  结束会议
                </button>
                <button v-if="isSelfIn(m)" class="am-btn-chip am-btn-joined">
                  <i class="am-btn-icon ri-check-line" />已入会
                </button>
                <button v-else class="am-btn-solid" @click="handleJoin(m)">
                  入会
                </button>
              </template>
              <template v-else-if="isScheduled(m)">
                <button
                  v-if="m.meetingNo"
                  class="am-btn-line"
                  @click="handleShare(m)"
                >
                  <i class="am-btn-icon ri-share-forward-line" />分享
                </button>
                <button
                  v-if="m.managed && m.isHost"
                  class="am-btn-line"
                  @click="handleEdit(m)"
                >
                  修改会议
                </button>
                <button
                  v-if="m.managed && m.isHost"
                  class="am-btn-line am-btn-danger"
                  @click="handleCancel(m)"
                >
                  取消会议
                </button>
                <button v-if="isSelfIn(m)" class="am-btn-chip am-btn-joined">
                  <i class="am-btn-icon ri-check-line" />已入会
                </button>
                <button v-else class="am-btn-solid" @click="handleJoin(m)">
                  入会
                </button>
              </template>
              <template v-else>
                <button
                  v-if="hasRecording(m)"
                  class="am-btn-line"
                  @click="handleRecord(m)"
                >
                  <i class="am-btn-icon ri-play-line" />查看录制
                </button>
              </template>
            </div>
          </div>
        </div>
      </div>

      <div v-else class="am-empty">
        <div class="am-empty-icon ri-clipboard-line" />
        <div class="am-empty-text">
          {{ activeTab === "upcoming" ? "暂无待开始的会议" : "暂无历史会议" }}
        </div>
        <div class="am-empty-sub">
          {{
            activeTab === "upcoming"
              ? "在首页点击「预约」安排新的日程"
              : "结束会议后将自动归档到此处"
          }}
        </div>
      </div>
    </div>

    <ScheduleMeetingDialog
      v-model="showScheduleDialog"
      :meeting="editingMeeting"
      @created="load"
    />
    <MeetingAssistant
      v-if="replayMeeting"
      :model-value="true"
      initial-tab="record"
      :meeting-id="Number(replayMeeting.id)"
      :number="String(replayMeeting.meetingNo || '')"
      @update:model-value="replayMeeting = null"
    />
    <MeetingDetailDialog v-model="showDetail" :meeting="detailMeeting" />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from "vue";
import { useRouter } from "vue-router";
import { ElMessage, ElMessageBox } from "element-plus";
import ScheduleMeetingDialog from "@/components/dialogs/ScheduleMeetingDialog.vue";
import MeetingAssistant from "@/components/meeting/MeetingAssistant.vue";
import MeetingDetailDialog from "@/components/dialogs/MeetingDetailDialog.vue";
import MyMeetingOverview from "@/components/meeting/MyMeetingOverview.vue";
import {
  getMeetingList,
  cancelMeeting,
  stopMeeting,
  precheckMeeting,
  endReasonLabel,
  type MeetingVo,
} from "@/api/meeting";
import { useMeetingStore } from "@/store/meeting";
import { getDict, dictLabelSync, dictTagTypeSync, DICT } from "@/api/dict";
import { formatTime, meetingEndIso } from "@/utils/time";
import { copyMeetingInvite, preJoinPath } from "@/utils/joinFlow";
import { formatMeetingNo } from "@/utils/meetingNo";
import { getRecordingList } from "@/api/recording";
import { assistantRequest } from "@/api/assistant";

const router = useRouter();
const meetingStore = useMeetingStore();
const activeTab = ref<"upcoming" | "history" | "overview">("upcoming");
const keyword = ref("");
const loading = ref(false);
const upcomingList = ref<MeetingVo[]>([]);
const historyList = ref<MeetingVo[]>([]);
const showScheduleDialog = ref(false);
const showDetail = ref(false);
const replayMeeting = ref<MeetingVo | null>(null);
const detailMeeting = ref<MeetingVo | null>(null);
const editingMeeting = ref<MeetingVo | null>(null);

let searchTimer: ReturnType<typeof setTimeout> | null = null;

const displayList = computed(() =>
  activeTab.value === "upcoming" ? upcomingList.value : historyList.value,
);

// 原型按日期分组（今天 / 明天 / 周X），组的先后随时刻走：待开始从近到远，历史从新到旧。
const groups = computed(() => {
  const map = new Map<string, MeetingVo[]>();
  for (const m of displayList.value) {
    const label = groupLabel(m.startTime);
    if (!map.has(label)) map.set(label, []);
    map.get(label)!.push(m);
  }
  const earliest = (items: MeetingVo[]) => {
    const ts = items
      .map((m) => new Date(m.startTime).getTime())
      .filter((t) => !isNaN(t));
    return ts.length ? Math.min(...ts) : Number.MAX_SAFE_INTEGER;
  };
  const dir = activeTab.value === "upcoming" ? 1 : -1;
  return [...map.entries()]
    .map(([label, items]) => ({ label, items }))
    .sort((a, b) => dir * (earliest(a.items) - earliest(b.items)));
});

function groupLabel(iso: string) {
  const d = new Date(iso);
  if (isNaN(d.getTime())) return "时间待定";
  const today = new Date();
  const dayOf = (x: Date) =>
    new Date(x.getFullYear(), x.getMonth(), x.getDate()).getTime();
  const diff = (dayOf(d) - dayOf(today)) / 86400000;
  if (diff === 0) return "今天";
  if (diff === 1) return "明天";
  if (diff === -1) return "昨天";
  const week = ["周日", "周一", "周二", "周三", "周四", "周五", "周六"][
    d.getDay()
  ];
  return `${week} ${d.getMonth() + 1}月${d.getDate()}日`;
}

function clock(iso: string) {
  return isNaN(new Date(iso).getTime()) ? "--:--" : formatTime(iso);
}

const readyRecordingIds = ref(new Set<string>());
const meetingFacts = ref<
  Record<string, { transcription: boolean; minutes: boolean; assistantRecording: boolean }>
>({});
let enrichGen = 0;

function hasCloudRecording(m: MeetingVo) {
  const id = m.thirdPartyMeetingId;
  return !!id && readyRecordingIds.value.has(id);
}

function hasRecording(m: MeetingVo) {
  return (
    hasCloudRecording(m) ||
    m.recordingState === "ready" ||
    !!meetingFacts.value[String(m.id)]?.assistantRecording
  );
}

function isPast(m: MeetingVo) {
  return !isRunning(m) && !isScheduled(m);
}

function factLine(m: MeetingVo) {
  if (!isPast(m)) return "";
  const fact = meetingFacts.value[String(m.id)];
  const parts: string[] = [];
  if (typeof m.participantCount === "number") parts.push(`${m.participantCount} 人参加`);
  if (fact) {
    parts.push(fact.transcription ? "已开转录" : "未开转录");
    parts.push(fact.minutes ? "有纪要" : "无纪要");
  }
  if (hasRecording(m)) parts.push("有录制");
  return parts.join(" · ");
}

function isSelfIn(m: MeetingVo) {
  return (
    meetingStore.inMeeting &&
    String(meetingStore.meetingNo) === String(m.meetingNo)
  );
}

function switchTab(tab: "upcoming" | "history" | "overview") {
  activeTab.value = tab;
  if (tab === "overview") return;
  keyword.value = "";
  void load();
}

// 关键字交给后端过滤（主题/本地号/三方号三列 LIKE），不是本地截断当前页。
function onSearch() {
  if (searchTimer) clearTimeout(searchTimer);
  searchTimer = setTimeout(() => load(), 300);
}

function statusLabel(s: string) {
  return dictLabelSync(DICT.meetingStatus, s) || s;
}

function isRunning(m: MeetingVo) {
  return m.status === "running" || m.status === "starting";
}

function isScheduled(m: MeetingVo) {
  return m.status === "scheduled";
}

// 画布只给了 待开始=橙 / 进行中=蓝 / 已结束=灰 三态的取色；其余状态（启动中/失败/已取消）
// 按 sys_dict_data.tag_type 落色，不再新写状态 switch。
const CANVAS_CHIP_STATUS = ["scheduled", "running", "ended"];

function chipClass(m: MeetingVo) {
  if (CANVAS_CHIP_STATUS.includes(m.status)) return "chip-" + m.status;
  return "chip-" + (dictTagTypeSync(DICT.meetingStatus, m.status) || "ended");
}

function chipGlyph(m: MeetingVo) {
  if (CANVAS_CHIP_STATUS.includes(m.status))
    return m.status === "scheduled" ? "ri-time-line" : "ri-check-line";
  const tag = dictTagTypeSync(DICT.meetingStatus, m.status);
  if (tag === "warning") return "ri-time-line";
  if (tag === "danger") return "ri-error-warning-line";
  return "ri-check-line";
}

async function load() {
  loading.value = true;
  const kw = keyword.value.trim();
  try {
    const [upcoming, history] = await Promise.all([
      getMeetingList({
        pageNum: 1,
        pageSize: 100,
        status: "scheduled",
        keyword: kw,
      }),
      getMeetingList({
        pageNum: 1,
        pageSize: 100,
        status: "ended",
        keyword: kw,
      }),
    ]);
    upcomingList.value = upcoming.rows || [];
    historyList.value = history.rows || [];
    void loadRecordings();
    void enrichHistory(history.rows || []);

    const running = await getMeetingList({
      pageNum: 1,
      pageSize: 100,
      status: "running",
      keyword: kw,
    });
    if (running.rows?.length) {
      upcomingList.value = [...running.rows, ...upcomingList.value];
    }
  } catch {
    /* 提示由 request 拦截器统一给出 */
  } finally {
    loading.value = false;
  }
}

async function handleJoin(m: MeetingVo) {
  if (m.meetingNo) {
    const res = await precheckMeeting(m.meetingNo);
    if (res.data && !res.data.joinable) {
      ElMessage.error(res.data.message || "会议不可加入");
      return;
    }
  }
  router.push(preJoinPath(m));
}

async function handleShare(m: MeetingVo) {
  const ok = await copyMeetingInvite({
    hostName: m.creatorName || m.hostName || "",
    title: m.title,
    meetingNo: m.meetingNo,
    startTime: m.startTime || m.startedAt,
    durationMinutes: m.durationMinutes,
  });
  if (ok) ElMessage.success("已复制会议邀请信息，可直接发送给参会人");
  else ElMessage.warning("复制失败，请手动复制会议号");
}

function handleEdit(m: MeetingVo) {
  editingMeeting.value = m;
  showScheduleDialog.value = true;
}

async function handleCancel(m: MeetingVo) {
  try {
    await ElMessageBox.confirm(
      `确定取消会议「${m.title}」？取消后仍保留这条记录。`,
      "取消会议",
      {
        type: "warning",
        confirmButtonText: "确定取消",
        cancelButtonText: "返回",
      },
    );
  } catch {
    return;
  }
  try {
    await cancelMeeting(m.id);
    ElMessage.success("会议已取消");
    load();
  } catch {
    /* 后端 msg 由 request 拦截器统一弹一次，这里只收尾、不再二次加工 */
  }
}

// 删除会议已随后端 DELETE 接口下线（取消保留行，就是唯一的移除方式）。
async function handleStop(m: MeetingVo) {
  try {
    await ElMessageBox.confirm(
      `确定结束会议「${m.title}」？所有参会者会被移出。`,
      "结束会议",
      { type: "warning" },
    );
  } catch {
    return;
  }
  try {
    await stopMeeting(m.id);
    ElMessage.success("会议已结束");
    load();
  } catch {
    /* 后端 msg 由 request 拦截器统一弹一次，这里只收尾、不再二次加工 */
  }
}

function goDetail(m: MeetingVo) {
  detailMeeting.value = m;
  showDetail.value = true;
}

async function loadRecordings() {
  try {
    const recordings = await getRecordingList({ pageNum: 1, pageSize: 100, days: 90 });
    const ready = new Set<string>();
    for (const row of recordings.rows || []) {
      if (row.meetingId && row.playbackUrl) ready.add(row.meetingId);
    }
    readyRecordingIds.value = ready;
  } catch {
    readyRecordingIds.value = new Set();
  }
}

async function enrichHistory(rows: MeetingVo[]) {
  const gen = ++enrichGen;
  const queue = rows.filter((m) => m.id && isPast(m));
  const next = { ...meetingFacts.value };
  const worker = async () => {
    while (gen === enrichGen && queue.length) {
      const m = queue.shift();
      if (!m) return;
      try {
        const res = await assistantRequest(
          `meetings/${m.id}/state`,
          {},
          m.meetingNo || undefined,
        );
        const data = (await res.json()) as {
          captions?: unknown[];
          minutes?: { body?: string } | null;
          minutesStatus?: string;
          transcription?: { active?: boolean };
          files?: Array<{ status?: string }>;
          managedCaptures?: Array<{ readyFiles?: number }>;
        };
        if (gen !== enrichGen) return;
        const files = data.files || [];
        const captures = data.managedCaptures || [];
        next[String(m.id)] = {
          transcription:
            (data.captions?.length ?? 0) > 0 ||
            !!data.transcription?.active ||
            data.minutesStatus === "ready" ||
            !!data.minutes?.body,
          minutes: data.minutesStatus === "ready" || !!data.minutes?.body,
          assistantRecording:
            files.some((f) => f.status === "ready") ||
            captures.some((c) => (c.readyFiles ?? 0) > 0),
        };
        meetingFacts.value = { ...next };
      } catch {
        /* 没权限或助手未就绪时不编造转录、纪要状态 */
      }
    }
  };
  await Promise.all([worker(), worker(), worker(), worker()]);
}

function handleRecord(m: MeetingVo) {
  if (hasCloudRecording(m) && m.thirdPartyMeetingId) {
    router.push(`/recordings/play/${encodeURIComponent(m.thirdPartyMeetingId)}`);
    return;
  }
  replayMeeting.value = m;
}

onMounted(() => {
  void getDict(DICT.meetingStatus);
  void load();
});
</script>

<style scoped>
.am-page {
  min-height: 100%;
  display: flex;
  flex-direction: column;
}

.am-topbar {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  padding: 16px 20px 0;
  flex-wrap: wrap;
}

.am-tabs {
  display: flex;
  gap: 32px;
}

/* 画布 页签-待开始会议：15/SemiBold #165DFF + 3px 下划线；未选中 15/Medium #64748B */
.am-tab {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  font-size: 15px;
  font-weight: 500;
  font-family: inherit;
  color: var(--text-tertiary);
  background: none;
  border: none;
  padding: 0 0 10px;
  cursor: pointer;
}

.am-tab::after {
  content: "";
  width: 100%;
  height: 3px;
  border-radius: 2px;
  background: transparent;
}

.am-tab.active {
  color: var(--primary-text);
  font-weight: 600;
}

.am-tab.active::after {
  background: var(--primary);
}

.am-search-group {
  display: flex;
  align-items: center;
  gap: 12px;
}

.am-search-wrap {
  position: relative;
  width: 320px;
}

/* 画布 搜索框：320×42、白底、#E2E8F0 描边、r11，图标 16 + gap 8 */
.am-search-icon {
  position: absolute;
  left: 16px;
  top: 50%;
  transform: translateY(-50%);
  font-size: 16px;
  color: var(--text-muted);
  pointer-events: none;
}

.am-search {
  width: 100%;
  height: 42px;
  padding: 0 16px 0 40px;
  background: var(--bg-card);
  border: 1px solid var(--border-color);
  border-radius: 11px;
  color: var(--text-primary);
  font-size: 14px;
  outline: none;
}

.am-search:focus {
  border-color: var(--primary);
}

.am-search-btn {
  height: 42px;
  padding: 0 20px;
  background: var(--primary);
  border: none;
  border-radius: 11px;
  color: #fff;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
}

.am-tab-divider {
  height: 1px;
  background: var(--border-color);
  margin: 4px 0 0;
}

.am-content {
  padding: 0;
}

.am-panel {
  background: var(--bg-card);
  border: 1px solid var(--border-soft);
  border-radius: 18px;
  padding: 16px 18px;
}

.am-group + .am-group {
  margin-top: 18px;
}

.am-group-head {
  display: flex;
  align-items: center;
  gap: 12px;
}

/* 画布 分组-昨天：14/SemiBold #334155 */
.am-group-label {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-secondary);
  flex-shrink: 0;
}

.am-group-line {
  flex: 1;
  height: 1px;
  background: var(--border-soft);
}

/* 画布 会议行：列间 gap 16、行高 pad [18,20]、r14；行与行 gap 12，分组标题到首行 16 */
.am-row {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-top: 12px;
  padding: 18px 20px;
  background: var(--bg-input);
  border: 1px solid var(--border-soft);
  border-radius: 14px;
}

.am-group-head + .am-row {
  margin-top: 16px;
}

.am-row-time {
  display: flex;
  align-items: center;
  flex-shrink: 0;
}

.am-time-range {
  font-size: 15px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  color: var(--text-primary);
  white-space: nowrap;
}

.am-row-facts {
  font-size: 12px;
  color: var(--text-tertiary);
  white-space: nowrap;
}
.am-row-facts::before {
  content: "·";
  margin-right: 8px;
}

.am-row-info {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

/* 画布 标题行：gap 12；标题 16/SemiBold #0F172A */
.am-row-title-line {
  display: flex;
  align-items: center;
  gap: 12px;
}

.am-row-title {
  font-size: 16px;
  font-weight: 600;
  color: var(--text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  cursor: pointer;
}

.am-row-title:hover {
  color: var(--primary-text);
}

.am-status-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 22px;
  padding: 0 9px;
  border-radius: 7px;
  font-size: 12px;
  flex-shrink: 0;
}

.am-chip-dot {
  width: 8px;
  height: 6px;
  border-radius: var(--radius-pill);
  background: currentColor;
}

.am-chip-icon {
  font-size: 12px;
  line-height: 1;
}

/* 画布给定的三态：进行中 #E8F0FF/#165DFF、待开始 #FFF7E8/#D97706、已结束 #F1F5F9/#64748B */
.chip-running {
  background: var(--primary-soft);
  color: var(--primary-text);
}

.chip-scheduled,
.chip-warning {
  background: var(--warning-bg);
  color: var(--warning-text);
}

.chip-ended,
.chip-cancelled,
.chip-info {
  background: var(--bg-hover);
  color: var(--text-tertiary);
}

/* 画布没画的状态（启动失败等）按字典 tag_type 落色 */
.chip-danger {
  background: var(--danger-bg);
  color: var(--danger-text);
}

.chip-success {
  background: var(--bg-hover);
  color: var(--success-text);
}

/* 画布 会议号行：gap 8、13/Regular #64748B，图标是 ri-hashtag */
.am-row-no {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  font-size: 13px;
  color: var(--text-tertiary);
  white-space: nowrap;
}

.am-no-text {
  flex-shrink: 0;
}

.am-no-icon {
  font-weight: 700;
}

/* 画布 操作按钮组：gap 8，行尾右侧 */
.am-row-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
  flex-wrap: wrap;
  justify-content: flex-end;
}

/* 按钮 token：h38、r10、pad 0 16、13/Medium #334155、白底 #E2E8F0 描边 */
.am-btn-line,
.am-btn-solid,
.am-btn-chip {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
  font-family: inherit;
  white-space: nowrap;
}

.am-btn-line {
  height: 38px;
  padding: 0 16px;
  background: var(--bg-card);
  border: 1px solid var(--border-color);
  border-radius: 10px;
  color: var(--text-secondary);
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
}

.am-btn-line:hover {
  border-color: var(--primary);
  color: var(--primary-text);
}

.am-btn-danger {
  border-color: var(--danger-border);
  color: var(--danger-text);
}

.am-btn-danger:hover {
  border-color: var(--danger);
  color: var(--danger-text);
}

/* 入会：pad 0 20、实心主色、13/SemiBold */
.am-btn-solid {
  height: 38px;
  padding: 0 20px;
  background: var(--primary);
  border: none;
  border-radius: 10px;
  color: #fff;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
}

/* 已入会：pad 0 18、#E8F0FF 底 + 15 图标，是状态回执不是动作，故不可点 */
.am-btn-chip {
  height: 38px;
  padding: 0 18px;
  border: none;
  border-radius: 10px;
  font-size: 13px;
  font-weight: 600;
  cursor: default;
}

.am-btn-joined {
  background: var(--primary-soft);
  color: var(--primary-text);
}

.am-btn-icon {
  font-size: 15px;
  font-style: normal;
  line-height: 1;
}

.am-loading {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
  padding: 80px 0;
  color: var(--text-muted);
}

.am-spinner {
  width: 22px;
  height: 22px;
  border: 2px solid var(--border-color);
  border-top-color: var(--primary);
  border-radius: 50%;
  animation: am-spin 0.8s linear infinite;
}

@keyframes am-spin {
  to {
    transform: rotate(360deg);
  }
}

.am-empty {
  padding: 72px 0;
  text-align: center;
}

.am-empty-icon {
  font-size: 40px;
  opacity: 0.5;
}

.am-empty-text {
  margin-top: 12px;
  font-size: 15px;
  color: var(--text-secondary);
}

.am-empty-sub {
  margin-top: 6px;
  font-size: 13px;
  color: var(--text-muted);
}
.am-end-reason {
  display: inline-flex;
  align-items: center;
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 11.5px;
  font-weight: 500;
  white-space: nowrap;
}
.am-end-reason.is-normal {
  background: var(--bg-hover);
  color: var(--text-muted);
}
.am-end-reason.is-abnormal {
  background: rgba(245, 158, 11, 0.14);
  color: var(--warning-text, #b45309);
}
</style>
