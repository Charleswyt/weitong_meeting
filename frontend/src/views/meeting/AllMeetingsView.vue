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
          <span class="am-tab-label"
            ><i
              class="ri-calendar-schedule-line"
              aria-hidden="true"
            />待开会议</span
          >
        </button>
        <button
          class="am-tab"
          role="tab"
          :class="{ active: activeTab === 'history' }"
          :aria-selected="activeTab === 'history'"
          @click="switchTab('history')"
        >
          <span class="am-tab-label"
            ><i class="ri-history-line" aria-hidden="true" />历史会议</span
          >
        </button>
        <button
          class="am-tab"
          role="tab"
          :class="{ active: activeTab === 'overview' }"
          :aria-selected="activeTab === 'overview'"
          @click="switchTab('overview')"
        >
          <span class="am-tab-label"
            ><i
              class="ri-bar-chart-box-line"
              aria-hidden="true"
            />会议概览</span
          >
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

    <div
      v-if="activeTab === 'history'"
      class="am-filters"
      role="search"
      aria-label="会议筛选"
    >
      <div class="am-filters-card">
        <div class="am-filter-block am-filter-block-kind">
          <span class="am-filter-label">会议类型</span>
          <el-select
            v-model="filterKind"
            class="am-filter-select"
            placeholder="全部"
            aria-label="会议类型"
            @change="onFilterChange"
          >
            <el-option
              v-for="opt in kindOptions"
              :key="opt.value || 'all'"
              :label="opt.label"
              :value="opt.value"
            />
          </el-select>
        </div>

        <div class="am-filter-block am-filter-block-time">
          <span class="am-filter-label">会议时间</span>
          <div class="am-time-row">
            <el-date-picker
              v-model="dateRange"
              type="daterange"
              unlink-panels
              range-separator="至"
              start-placeholder="开始"
              end-placeholder="结束"
              format="YYYY-MM-DD"
              value-format="YYYY-MM-DD"
              :shortcuts="dateShortcuts"
              :clearable="true"
              class="am-date-range"
              popper-class="am-date-popper"
              @change="onDateRangeChange"
            />
            <div
              class="am-seg am-seg-compact"
              role="group"
              aria-label="快捷时间"
            >
              <button
                v-for="opt in timeQuickOptions"
                :key="opt.value"
                type="button"
                class="am-seg-btn"
                :class="{ active: timePreset === opt.value }"
                @click="pickTimePreset(opt.value)"
              >
                {{ opt.label }}
              </button>
            </div>
          </div>
        </div>

        <div class="am-filter-block am-filter-block-duration">
          <span class="am-filter-label">会议时长</span>
          <el-select
            v-model="filterDuration"
            class="am-filter-select"
            placeholder="全部"
            aria-label="会议时长"
            @change="onFilterChange"
          >
            <el-option
              v-for="opt in durationOptions"
              :key="opt.value || 'all'"
              :label="opt.label"
              :value="opt.value"
            />
          </el-select>
        </div>

        <div class="am-filter-block am-filter-block-flags">
          <span class="am-filter-label">内容标记</span>
          <div class="am-flag-row">
            <button
              type="button"
              class="am-flag"
              :class="{ active: filterHasRecording }"
              @click="toggleRecording"
            >
              <i class="ri-movie-line" aria-hidden="true" />
              有录制
            </button>
            <button
              type="button"
              class="am-flag"
              :class="{ active: filterHasMinutes }"
              @click="toggleMinutes"
            >
              <i class="ri-file-text-line" aria-hidden="true" />
              有纪要
            </button>
            <button
              type="button"
              class="am-filter-reset"
              :disabled="!filtersDirty"
              @click="resetFilters"
            >
              <i class="ri-refresh-line" aria-hidden="true" />
              重置
            </button>
          </div>
        </div>
      </div>
    </div>

    <div class="am-content">
      <MyMeetingOverview v-if="activeTab === 'overview'" />

      <div v-else-if="loading" class="am-loading">
        <div class="am-spinner"></div>
        <span>加载中...</span>
      </div>

      <template v-else-if="filteredList.length">
        <div class="am-panel">
          <div v-for="g in pageGroups" :key="g.label" class="am-group">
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
                    {{
                      m.meetingNo ? formatMeetingNo(m.meetingNo) : "尚未同步"
                    }}</span
                  >
                  <span v-if="factLine(m)" class="am-row-facts">{{
                    factLine(m)
                  }}</span>
                </div>
              </div>
              <div class="am-row-actions">
                <template v-if="isRunning(m)">
                  <button
                    v-if="m.meetingNo"
                    class="am-btn-line"
                    @click="handleShare(m)"
                  >
                    <i class="am-btn-icon ri-mail-send-line" />邀请
                  </button>
                  <button
                    v-if="m.managed && m.isHost"
                    class="am-btn-line"
                    @click="handleStop(m)"
                  >
                    <i class="am-btn-icon ri-stop-circle-line" />结束会议
                  </button>
                  <button v-if="isSelfIn(m)" class="am-btn-chip am-btn-joined">
                    <i class="am-btn-icon ri-check-line" />已入会
                  </button>
                  <button v-else class="am-btn-solid" @click="handleJoin(m)">
                    <i class="am-btn-icon ri-login-circle-line" />入会
                  </button>
                </template>
                <template v-else-if="isScheduled(m)">
                  <button
                    v-if="m.meetingNo"
                    class="am-btn-line"
                    @click="handleShare(m)"
                  >
                    <i class="am-btn-icon ri-mail-send-line" />邀请
                  </button>
                  <button
                    v-if="m.managed && m.isHost"
                    class="am-btn-line"
                    @click="handleEdit(m)"
                  >
                    <i class="am-btn-icon ri-edit-line" />修改
                  </button>
                  <button
                    v-if="m.managed && m.isHost"
                    class="am-btn-line am-btn-danger"
                    @click="handleCancel(m)"
                  >
                    <i class="am-btn-icon ri-close-circle-line" />取消
                  </button>
                  <button v-if="isSelfIn(m)" class="am-btn-chip am-btn-joined">
                    <i class="am-btn-icon ri-check-line" />已入会
                  </button>
                  <button v-else class="am-btn-solid" @click="handleJoin(m)">
                    <i class="am-btn-icon ri-login-circle-line" />入会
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

        <div class="am-pager">
          <span class="am-pager-meta"
            >共
            {{ activeTab === "history" ? historyTotal : filteredList.length }}
            场 · 第 {{ pageNum }} / {{ totalPages }} 页</span
          >
          <div class="am-pager-btns">
            <button
              type="button"
              class="am-pager-btn"
              :disabled="pageNum <= 1"
              @click="goPage(pageNum - 1)"
            >
              上一页
            </button>
            <button
              v-for="p in pageWindow"
              :key="p"
              type="button"
              class="am-pager-btn"
              :class="{ active: p === pageNum }"
              @click="goPage(p)"
            >
              {{ p }}
            </button>
            <button
              type="button"
              class="am-pager-btn"
              :disabled="pageNum >= totalPages"
              @click="goPage(pageNum + 1)"
            >
              下一页
            </button>
          </div>
        </div>
      </template>

      <div v-else class="am-empty">
        <div class="am-empty-icon ri-clipboard-line" />
        <div class="am-empty-text">
          {{
            activeTab === "history" && (filtersDirty || keyword.trim())
              ? "没有符合筛选条件的会议"
              : activeTab === "upcoming"
                ? "暂无待开始的会议"
                : "暂无历史会议"
          }}
        </div>
        <div class="am-empty-sub">
          {{
            activeTab === "history" && (filtersDirty || keyword.trim())
              ? "试试放宽时间、类型或取消「有录制 / 有纪要」"
              : activeTab === "upcoming"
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
import { ref, computed, onMounted, watch } from "vue";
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
import { businessDayKey, formatTime, meetingEndIso } from "@/utils/time";
import { copyMeetingInvite, preJoinPath } from "@/utils/joinFlow";
import { formatMeetingNo } from "@/utils/meetingNo";
const PAGE_SIZE = 10;
const UPCOMING_FETCH_SIZE = 50;

const router = useRouter();
const meetingStore = useMeetingStore();
const activeTab = ref<"upcoming" | "history" | "overview">("upcoming");
const keyword = ref("");
const loading = ref(false);
const upcomingList = ref<MeetingVo[]>([]);
const historyList = ref<MeetingVo[]>([]);
const historyTotal = ref(0);
const showScheduleDialog = ref(false);
const showDetail = ref(false);
const replayMeeting = ref<MeetingVo | null>(null);
const detailMeeting = ref<MeetingVo | null>(null);
const editingMeeting = ref<MeetingVo | null>(null);

const filterKind = ref("");
const filterDuration = ref("");
const filterHasRecording = ref(false);
const filterHasMinutes = ref(false);
/** 时间默认最近一个月；类型/时长/录制/纪要默认不限 */
const timePreset = ref<"all" | "7" | "30" | "90" | "custom">("30");
const rangeFrom = ref("");
const rangeTo = ref("");
const pageNum = ref(1);

const kindOptions = [
  { value: "", label: "全部" },
  { value: "scheduled", label: "预约" },
  { value: "interview", label: "面试" },
  { value: "class", label: "培训课堂" },
  { value: "quick", label: "快速" },
  { value: "share", label: "共享" },
  { value: "voice", label: "语音" },
] as const;

const durationOptions = [
  { value: "", label: "全部" },
  { value: "lt15", label: "< 15 分" },
  { value: "15to30", label: "15–30 分" },
  { value: "30to60", label: "30–60 分" },
  { value: "gt60", label: "> 60 分" },
] as const;

const timeQuickOptions = [
  { value: "7" as const, label: "近 7 天" },
  { value: "30" as const, label: "近一月" },
  { value: "90" as const, label: "近三月" },
  { value: "all" as const, label: "全部" },
];

let searchTimer: ReturnType<typeof setTimeout> | null = null;

const displayList = computed(() =>
  activeTab.value === "upcoming" ? upcomingList.value : historyList.value,
);

function shiftDay(base: Date, deltaDays: number): Date {
  const d = new Date(base.getTime());
  d.setHours(0, 0, 0, 0);
  d.setDate(d.getDate() + deltaDays);
  return d;
}

function presetRange(days: number): [Date, Date] {
  const today = new Date();
  today.setHours(0, 0, 0, 0);
  if (activeTab.value === "upcoming") {
    return [today, shiftDay(today, days)];
  }
  return [shiftDay(today, -days), today];
}

function applyTimePreset(preset: typeof timePreset.value) {
  if (preset === "all") {
    rangeFrom.value = "";
    rangeTo.value = "";
    return;
  }
  if (preset === "custom") return;
  const [from, to] = presetRange(Number(preset));
  rangeFrom.value = businessDayKey(from) || "";
  rangeTo.value = businessDayKey(to) || "";
}

function syncPresetFromRange() {
  if (!rangeFrom.value || !rangeTo.value) {
    timePreset.value = "all";
    return;
  }
  for (const days of [7, 30, 90] as const) {
    const [from, to] = presetRange(days);
    if (
      rangeFrom.value === (businessDayKey(from) || "") &&
      rangeTo.value === (businessDayKey(to) || "")
    ) {
      timePreset.value = String(days) as "7" | "30" | "90";
      return;
    }
  }
  timePreset.value = "custom";
}

const dateRange = computed({
  get(): [string, string] | null {
    if (!rangeFrom.value || !rangeTo.value) return null;
    return [rangeFrom.value, rangeTo.value];
  },
  set(v: [string, string] | null) {
    if (!v || !v[0] || !v[1]) {
      timePreset.value = "all";
      rangeFrom.value = "";
      rangeTo.value = "";
      return;
    }
    rangeFrom.value = v[0];
    rangeTo.value = v[1];
    syncPresetFromRange();
  },
});

const dateShortcuts = computed(() => [
  {
    text: activeTab.value === "upcoming" ? "未来 7 天" : "最近 7 天",
    value: () => presetRange(7),
  },
  {
    text: activeTab.value === "upcoming" ? "未来一个月" : "最近一个月",
    value: () => presetRange(30),
  },
  {
    text: activeTab.value === "upcoming" ? "未来三个月" : "最近三个月",
    value: () => presetRange(90),
  },
]);

const filtersDirty = computed(
  () =>
    !!filterKind.value ||
    !!filterDuration.value ||
    filterHasRecording.value ||
    filterHasMinutes.value ||
    timePreset.value !== "30",
);

function onFilterChange() {
  pageNum.value = 1;
  if (activeTab.value === "history") void loadHistory();
}

function toggleRecording() {
  filterHasRecording.value = !filterHasRecording.value;
  onFilterChange();
}

function toggleMinutes() {
  filterHasMinutes.value = !filterHasMinutes.value;
  onFilterChange();
}

function pickTimePreset(preset: "all" | "7" | "30" | "90") {
  timePreset.value = preset;
  applyTimePreset(preset);
  onFilterChange();
}

function onDateRangeChange() {
  onFilterChange();
}

function resetFilters() {
  filterKind.value = "";
  filterDuration.value = "";
  filterHasRecording.value = false;
  filterHasMinutes.value = false;
  timePreset.value = "30";
  applyTimePreset("30");
  pageNum.value = 1;
  if (activeTab.value === "history") void loadHistory();
}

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

function hasRecording(m: MeetingVo) {
  return m.recordingState === "ready";
}

function meetingHasMinutes(m: MeetingVo): boolean {
  return !!m.hasMinutes;
}

/** 历史走服务端筛选分页；待开直接展示当前页数据 */
const filteredList = computed(() => displayList.value);

const totalPages = computed(() => {
  if (activeTab.value === "history") {
    return Math.max(1, Math.ceil(historyTotal.value / PAGE_SIZE));
  }
  return Math.max(1, Math.ceil(filteredList.value.length / PAGE_SIZE));
});

const pageItems = computed(() => {
  if (activeTab.value === "history") return historyList.value;
  const start = (pageNum.value - 1) * PAGE_SIZE;
  return filteredList.value.slice(start, start + PAGE_SIZE);
});

const pageWindow = computed(() => {
  const total = totalPages.value;
  const cur = pageNum.value;
  const span = 5;
  let from = Math.max(1, cur - Math.floor(span / 2));
  let to = Math.min(total, from + span - 1);
  from = Math.max(1, to - span + 1);
  const pages: number[] = [];
  for (let p = from; p <= to; p += 1) pages.push(p);
  return pages;
});

function goPage(p: number) {
  if (p < 1 || p > totalPages.value) return;
  pageNum.value = p;
  if (activeTab.value === "history") void loadHistory();
}

// 当前页按日期分组：待开始从近到远，历史从新到旧。
const pageGroups = computed(() => {
  const map = new Map<string, MeetingVo[]>();
  for (const m of pageItems.value) {
    const label = groupLabel(m.startTime);
    if (!map.has(label)) map.set(label, []);
    map.get(label)!.push(m);
  }
  const earliest = (items: MeetingVo[]) => {
    const ts = items
      .map((x) => new Date(x.startTime).getTime())
      .filter((t) => !isNaN(t));
    return ts.length ? Math.min(...ts) : Number.MAX_SAFE_INTEGER;
  };
  const dir = activeTab.value === "upcoming" ? 1 : -1;
  return [...map.entries()]
    .map(([label, items]) => ({ label, items }))
    .sort((a, b) => dir * (earliest(a.items) - earliest(b.items)));
});

watch(totalPages, (n) => {
  if (pageNum.value > n) pageNum.value = n;
});

function isPast(m: MeetingVo) {
  return !isRunning(m) && !isScheduled(m);
}

function factLine(m: MeetingVo) {
  if (!isPast(m)) return "";
  const parts: string[] = [];
  if (typeof m.participantCount === "number")
    parts.push(`${m.participantCount} 人参加`);
  parts.push(meetingHasMinutes(m) ? "有纪要" : "无纪要");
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
  pageNum.value = 1;
  if (timePreset.value !== "all" && timePreset.value !== "custom") {
    applyTimePreset(timePreset.value);
  }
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

async function loadUpcoming() {
  const kw = keyword.value.trim();
  const [upcoming, running] = await Promise.all([
    getMeetingList({
      pageNum: 1,
      pageSize: UPCOMING_FETCH_SIZE,
      status: "scheduled",
      keyword: kw,
    }),
    getMeetingList({
      pageNum: 1,
      pageSize: UPCOMING_FETCH_SIZE,
      status: "running",
      keyword: kw,
    }),
  ]);
  upcomingList.value = [...(running.rows || []), ...(upcoming.rows || [])];
}

async function loadHistory() {
  const kw = keyword.value.trim();
  const params: Parameters<typeof getMeetingList>[0] = {
    pageNum: pageNum.value,
    pageSize: PAGE_SIZE,
    status: "ended",
    keyword: kw || undefined,
  };
  if (filterKind.value) params!.kind = filterKind.value;
  if (timePreset.value !== "all") {
    if (rangeFrom.value) params!.startFrom = rangeFrom.value;
    if (rangeTo.value) params!.startTo = rangeTo.value;
  }
  if (filterDuration.value) params!.durationBucket = filterDuration.value;
  if (filterHasRecording.value) params!.hasRecording = true;
  if (filterHasMinutes.value) params!.hasMinutes = true;
  const history = await getMeetingList(params);
  historyList.value = history.rows || [];
  historyTotal.value = history.total ?? historyList.value.length;
}

async function load() {
  loading.value = true;
  try {
    if (activeTab.value === "history") {
      await loadHistory();
    } else if (activeTab.value === "upcoming") {
      await loadUpcoming();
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

function handleRecord(m: MeetingVo) {
  if (m.recordingState === "ready" && m.thirdPartyMeetingId) {
    router.push(
      `/recordings/play/${encodeURIComponent(m.thirdPartyMeetingId)}`,
    );
    return;
  }
  replayMeeting.value = m;
}

onMounted(() => {
  applyTimePreset(timePreset.value);
  void getDict(DICT.meetingStatus);
  void load();
});
</script>

<style scoped>
.am-page {
  height: 100%;
  min-height: 0;
  display: flex;
  flex-direction: column;
}

.am-topbar {
  flex: 0 0 auto;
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

.am-tab-label {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.am-tab-label i {
  font-size: 16px;
  line-height: 1;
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
  flex: 0 0 auto;
  height: 1px;
  background: var(--border-color);
  margin: 4px 0 0;
}

.am-filters {
  flex: 0 0 auto;
  padding: 12px 20px 0;
  /* 按内容区宽度断排，勿用视口 media：1080p + 侧栏时卡只有 ~840px */
  container-type: inline-size;
  container-name: am-filters;
}

.am-filters-card {
  display: grid;
  /* 类型(下拉) | 时间 | 时长(下拉)；标记第二行 */
  grid-template-columns: 132px max-content 132px;
  justify-content: start;
  gap: 12px 16px;
  align-items: end;
  padding: 14px 16px;
  background: linear-gradient(
    180deg,
    color-mix(in srgb, var(--bg-card) 92%, #fff) 0%,
    var(--bg-card) 100%
  );
  border: 1px solid var(--border-soft);
  border-radius: 16px;
  box-shadow: 0 1px 0 color-mix(in srgb, #fff 55%, transparent) inset;
}

.am-filter-block-flags {
  grid-column: 1 / -1;
}

.am-filter-block {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 8px;
  min-width: 0;
}

.am-filter-label {
  flex: none;
  font-size: 12px;
  font-weight: 600;
  letter-spacing: 0.02em;
  color: var(--text-tertiary);
  line-height: 1.2;
}

.am-seg {
  display: inline-flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 2px;
  padding: 3px;
  background: var(--bg-input);
  border: 1px solid var(--border-soft);
  border-radius: 11px;
  width: fit-content;
  max-width: 100%;
  min-width: 0;
}

.am-filter-select {
  width: 132px;
}

.am-filter-select :deep(.el-select__wrapper) {
  min-height: 36px;
  height: 36px;
  padding: 0 10px;
  border-radius: 10px;
  box-shadow: 0 0 0 1px var(--border-color) inset;
  background: var(--bg-card);
}

.am-filter-select :deep(.el-select__wrapper:hover) {
  box-shadow: 0 0 0 1px
    color-mix(in srgb, var(--primary) 45%, var(--border-color)) inset;
}

.am-filter-select :deep(.el-select__wrapper.is-focused) {
  box-shadow: 0 0 0 1px var(--primary) inset !important;
}

.am-filter-select :deep(.el-select__selected-item),
.am-filter-select :deep(.el-select__placeholder) {
  font-size: 13px;
  line-height: 1;
}

.am-seg-compact {
  flex: 0 0 auto;
  flex-wrap: nowrap;
  height: 36px;
}

.am-seg-compact .am-seg-btn {
  height: 30px;
  padding: 0 10px;
  font-size: 12.5px;
}

.am-seg-btn {
  height: 30px;
  padding: 0 12px;
  border: none;
  border-radius: 8px;
  background: transparent;
  color: var(--text-secondary);
  font-size: 12.5px;
  font-weight: 500;
  font-family: inherit;
  cursor: pointer;
  white-space: nowrap;
  transition:
    background 0.15s ease,
    color 0.15s ease,
    box-shadow 0.15s ease;
}

.am-seg-btn:hover {
  color: var(--text-primary);
}

.am-seg-btn.active {
  background: var(--bg-card);
  color: var(--primary-text);
  box-shadow:
    0 1px 2px rgba(15, 23, 42, 0.06),
    0 0 0 1px color-mix(in srgb, var(--primary) 22%, transparent);
}

.am-time-row {
  display: flex;
  flex: 0 0 auto;
  flex-wrap: nowrap;
  align-items: center;
  gap: 8px;
  width: max-content;
  max-width: none;
}

.am-date-range {
  flex: 0 0 220px;
  width: 220px;
}

.am-date-range :deep(.el-input__wrapper),
.am-date-range :deep(.el-range-editor.el-input__wrapper) {
  width: 100%;
  min-height: 36px;
  height: 36px;
  padding: 0 8px;
  border-radius: 10px;
  box-shadow: 0 0 0 1px var(--border-color) inset;
  background: var(--bg-card);
}

.am-date-range :deep(.el-input__wrapper:hover),
.am-date-range :deep(.el-range-editor.el-input__wrapper:hover) {
  box-shadow: 0 0 0 1px
    color-mix(in srgb, var(--primary) 45%, var(--border-color)) inset;
}

.am-date-range :deep(.el-input__wrapper.is-focus),
.am-date-range :deep(.el-range-editor.is-active) {
  box-shadow: 0 0 0 1px var(--primary) inset !important;
}

.am-date-range :deep(.el-range-input) {
  flex: 1 1 0;
  width: 78px;
  font-size: 12.5px;
  line-height: 1;
  color: var(--text-primary);
}

.am-date-range :deep(.el-range-separator) {
  flex: 0 0 auto;
  width: 14px;
  padding: 0;
  color: var(--text-muted);
  font-size: 11px;
  line-height: 1;
}

.am-date-range :deep(.el-range__icon),
.am-date-range :deep(.el-range__close-icon) {
  color: var(--text-muted);
  font-size: 12px;
}

.am-flag-row {
  display: flex;
  flex: 1 1 auto;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.am-flag {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 36px;
  padding: 0 12px;
  border: 1px solid var(--border-color);
  border-radius: 10px;
  background: var(--bg-card);
  color: var(--text-secondary);
  font-size: 13px;
  font-weight: 500;
  font-family: inherit;
  cursor: pointer;
  transition:
    border-color 0.15s ease,
    background 0.15s ease,
    color 0.15s ease;
}

.am-flag i {
  font-size: 15px;
  line-height: 1;
}

.am-flag:hover {
  border-color: color-mix(in srgb, var(--primary) 40%, var(--border-color));
  color: var(--text-primary);
}

.am-flag.active {
  border-color: color-mix(in srgb, var(--primary) 55%, transparent);
  background: var(--primary-soft);
  color: var(--primary-text);
}

.am-filter-reset {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 36px;
  margin-left: auto;
  padding: 0 12px;
  border: none;
  border-radius: 10px;
  background: transparent;
  color: var(--text-tertiary);
  font-size: 13px;
  font-family: inherit;
  cursor: pointer;
}

.am-filter-reset i {
  font-size: 14px;
}

.am-filter-reset:hover:not(:disabled) {
  color: var(--primary-text);
  background: var(--primary-soft);
}

.am-filter-reset:disabled {
  opacity: 0.4;
  cursor: default;
}

/* 宽屏：标记并入第一行 */
@container am-filters (min-width: 1100px) {
  .am-filters-card {
    grid-template-columns: 132px max-content 132px minmax(220px, auto);
    align-items: end;
  }

  .am-filter-block-flags {
    grid-column: auto;
  }
}

/* 窄屏：全部纵排 */
@container am-filters (max-width: 640px) {
  .am-filters-card {
    grid-template-columns: 1fr;
    justify-content: stretch;
  }

  .am-filter-block-flags {
    grid-column: auto;
  }

  .am-filter-select {
    width: 100%;
  }

  .am-filter-reset {
    margin-left: 0;
  }

  .am-time-row {
    width: 100%;
    max-width: 100%;
    flex-wrap: wrap;
  }

  .am-date-range {
    flex: 0 1 220px;
    width: 220px;
    max-width: 100%;
  }
}

.am-content {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  padding: 16px 20px 16px;
}

.am-panel {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overflow-x: hidden;
  scrollbar-gutter: stable;
  background: var(--bg-card);
  border: 1px solid var(--border-soft);
  border-radius: 18px;
  padding: 16px 18px;
}

.am-pager {
  flex: 0 0 auto;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  margin-top: 12px;
  padding: 4px 2px 0;
}

.am-pager-meta {
  font-size: 13px;
  color: var(--text-tertiary);
}

.am-pager-btns {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.am-pager-btn {
  min-width: 36px;
  height: 34px;
  padding: 0 12px;
  border: 1px solid var(--border-color);
  border-radius: 9px;
  background: var(--bg-card);
  color: var(--text-secondary);
  font-size: 13px;
  font-family: inherit;
  cursor: pointer;
}

.am-pager-btn:hover:not(:disabled):not(.active) {
  border-color: var(--primary);
  color: var(--primary-text);
}

.am-pager-btn.active {
  border-color: var(--primary);
  background: var(--primary);
  color: #fff;
}

.am-pager-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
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
  flex: 1;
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
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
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
