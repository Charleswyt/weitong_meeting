<template>
  <Teleport to="body">
    <div
      class="modal-overlay"
      :class="{ show: modelValue }"
      @click.self="close"
    >
      <div
        class="schedule-modal iv-modal"
        :class="{ 'is-result': !!createdResult }"
        role="dialog"
        aria-modal="true"
        aria-label="创建"
      >
        <div class="schedule-header">
          <div class="wt-dlg-head-left">
            <i class="wt-dlg-icon ri-user-voice-line" />
            <h3>
              {{
                createdResult
                  ? resultHeading
                  : isEdit
                    ? "修改面试"
                    : "创建面试"
              }}
            </h3>
          </div>
          <button
            type="button"
            class="modal-close"
            aria-label="关闭"
            @click="close"
          >
            <i class="ri-close-line" />
          </button>
        </div>

        <!-- 创建成功结果视图 -->
        <div v-if="createdResult" class="schedule-body iv-body">
          <div class="iv-summary">
            <div class="iv-sum-main">
              <div class="iv-sum-title">{{ createdResult.title }}</div>
              <div class="iv-sum-meta">
                <span
                  ><i class="ri-hashtag" /><strong>{{
                    formatMeetingNo(createdResult.meetingNo) || "待同步"
                  }}</strong></span
                >
                <span
                  ><i class="ri-time-line" />{{ createdResult.startTime }}（{{
                    createdResult.durationMinutes
                  }}
                  分钟）</span
                >
              </div>
            </div>
            <button type="button" class="iv-copy-all" @click="copyAllAccounts">
              <i class="ri-file-copy-line" />
              <span>复制全部凭证</span>
            </button>
          </div>

          <div class="iv-table-wrap">
            <table class="iv-table">
              <thead>
                <tr>
                  <th>面试者</th>
                  <th>登录用户名</th>
                  <th>登录密码</th>
                  <th>面试时长</th>
                  <th>可开会次数</th>
                  <th>截止有效期</th>
                  <th class="iv-col-act">操作</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="acc in createdResult.accounts" :key="acc.username">
                  <td class="iv-td-name">{{ acc.candidateName }}</td>
                  <td class="iv-td-mono">{{ acc.username }}</td>
                  <td class="iv-td-mono">{{ acc.password }}</td>
                  <td class="iv-td-mono">{{ acc.slotMinutes || "—" }} 分</td>
                  <td class="iv-td-mono">{{ acc.maxJoins }} 次</td>
                  <td class="iv-td-mono">{{ acc.expiresAt }}</td>
                  <td class="iv-col-act">
                    <button
                      type="button"
                      class="iv-mini-btn"
                      @click="copyOneAccount(acc)"
                    >
                      <i class="ri-file-copy-line" />复制
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- 创建表单视图（严格对齐 ScheduleMeetingDialog 布局规范） -->
        <div v-else class="schedule-body iv-body">
          <div class="form-group-modal">
            <label>会议名称 <span class="required">*</span></label>
            <input v-model="form.title" type="text" maxlength="64" />
          </div>

          <div class="form-row-2">
            <div class="form-group-modal">
              <label>开始时间 <span class="required">*</span></label>
              <el-date-picker
                v-model="form.startTime"
                type="datetime"
                format="YYYY-MM-DD HH:mm"
                value-format="YYYY-MM-DD HH:mm:ss"
                :disabled-date="disabledPastDate"
                :clearable="false"
                class="iv-picker"
              />
            </div>
            <div class="form-group-modal">
              <label>预计时长</label>
              <div class="iv-duration-ro">{{ totalDurationLabel }}</div>
            </div>
          </div>

          <div class="form-group-modal">
            <label>面试者姓名 <span class="required">*</span></label>
            <div class="iv-add-row">
              <input
                ref="candidateInputEl"
                v-model="candidateInput"
                type="text"
                @keydown.enter="onCandidateEnter"
                @paste="onCandidatePaste"
              />
              <button type="button" class="iv-add-btn" @click="addCandidates">
                <i class="ri-add-line" />添加
              </button>
              <button
                type="button"
                class="iv-add-btn"
                @click="fileInputEl?.click()"
              >
                <i class="ri-upload-2-line" />导入
              </button>
              <input
                ref="fileInputEl"
                type="file"
                accept=".txt,.csv,text/plain,text/csv"
                hidden
                @change="onImportFile"
              />
            </div>
            <div v-if="form.candidates.length" class="iv-chips">
              <span
                v-for="(c, idx) in form.candidates"
                :key="`${c.userId ?? 'n'}-${idx}`"
                class="iv-chip iv-chip-slot"
                draggable="true"
                @dragstart="onChipDragStart(idx, $event)"
                @dragover.prevent
                @drop="onChipDrop(idx)"
              >
                <i class="ri-draggable" />
                <span class="iv-chip-ord">{{ idx + 1 }}</span>
                <span>{{ c.name }}</span>
                <label class="iv-chip-slot-lab">
                  <select
                    v-model.number="c.slotMinutes"
                    class="iv-chip-slot-sel"
                    @click.stop
                  >
                    <option
                      v-for="opt in slotOptions"
                      :key="opt"
                      :value="opt"
                    >
                      {{ opt }} 分
                    </option>
                  </select>
                </label>
                <button
                  type="button"
                  class="iv-chip-del"
                  aria-label="移除"
                  @click="removeCandidate(idx)"
                >
                  <i class="ri-close-line" />
                </button>
              </span>
            </div>
          </div>

          <template v-if="!isEdit">
            <div class="form-row-2">
              <div class="form-group-modal">
                <label>每人默认时长</label>
                <select
                  v-model.number="form.slotMinutes"
                  class="form-select"
                  @change="onDefaultSlotChange"
                >
                  <option v-for="opt in slotOptions" :key="opt" :value="opt">
                    {{ opt }} 分钟
                  </option>
                </select>
              </div>
              <div class="form-group-modal">
                <label>超时处理</label>
                <select v-model="form.overtimePolicy" class="form-select">
                  <option value="remind">超时提醒</option>
                  <option value="force">强制退出</option>
                </select>
              </div>
            </div>

            <div class="form-row-2">
              <div class="form-group-modal">
                <label>可开会次数</label>
                <input
                  v-model.number="form.maxJoins"
                  type="number"
                  min="1"
                  max="100"
                />
              </div>
              <div class="form-group-modal">
                <label>账号截止期限 <span class="required">*</span></label>
                <el-date-picker
                  v-model="form.expiresAt"
                  type="datetime"
                  format="YYYY-MM-DD HH:mm"
                  value-format="YYYY-MM-DD HH:mm:ss"
                  :disabled-date="disabledPastDate"
                  :clearable="false"
                  class="iv-picker"
                  @change="onExpiresManual"
                />
              </div>
            </div>
          </template>
        </div>

        <div class="modal-footer">
          <template v-if="createdResult">
            <button
              v-if="!createdIsUpdate"
              type="button"
              class="btn-cancel"
              @click="resetToForm"
            >
              继续
            </button>
            <button type="button" class="btn-confirm" @click="close">
              完成
            </button>
          </template>
          <template v-else>
            <button
              type="button"
              class="btn-cancel"
              :disabled="submitting"
              @click="close"
            >
              取消
            </button>
            <button
              type="button"
              class="btn-confirm"
              :disabled="submitting"
              @click="handleSubmit"
            >
              {{
                submitting
                  ? isEdit
                    ? "保存中..."
                    : "创建中..."
                  : isEdit
                    ? "保存修改"
                    : "创建"
              }}
            </button>
          </template>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import { ElMessage } from "element-plus";
import {
  createInterviewRoom,
  getInterviewQueue,
  updateInterviewRoster,
  type InterviewAccountVo,
  type InterviewCreateRes,
  type MeetingVo,
} from "@/api/meeting";
import { formatMeetingNo } from "@/utils/meetingNo";
import { copyText } from "@/utils/clipboard";

const props = defineProps<{
  modelValue: boolean;
  meeting?: MeetingVo | null;
}>();
const emit = defineEmits<{
  (e: "update:modelValue", v: boolean): void;
  (e: "created", res?: InterviewCreateRes): void;
}>();

const isEdit = computed(
  () => !!props.meeting && props.meeting.kind === "interview",
);

const MAX_CANDIDATES = 50;
const slotOptions = [10, 15, 20, 30, 45, 60, 90, 120];
const submitting = ref(false);
const candidateInput = ref("");
const candidateInputEl = ref<HTMLInputElement | null>(null);
const fileInputEl = ref<HTMLInputElement | null>(null);
const createdResult = ref<InterviewCreateRes | null>(null);
/** 结果视图是否来自「修改」保存（仅展示新增账号，无「继续」）。 */
const createdIsUpdate = ref(false);
/** 用户是否手动改过截止期限；未改时随会议开始时间/时长自动对齐。 */
const expiresTouched = ref(false);

type CandidateDraft = { userId?: number; name: string; slotMinutes: number };

const form = reactive({
  title: "",
  startTime: "",
  durationMinutes: 20,
  candidates: [] as CandidateDraft[],
  slotMinutes: 20,
  overtimePolicy: "remind" as "remind" | "force",
  maxJoins: 1,
  expiresAt: "",
});

const totalDurationMinutes = computed(() => {
  if (!form.candidates.length) return Math.max(1, Number(form.slotMinutes) || 20);
  return form.candidates.reduce(
    (sum, c) => sum + Math.max(1, Math.round(Number(c.slotMinutes) || 20)),
    0,
  );
});
const totalDurationLabel = computed(() => {
  const mins = totalDurationMinutes.value;
  if (mins < 60) return `${mins} 分钟`;
  const h = Math.floor(mins / 60);
  const m = mins % 60;
  return m ? `${h} 小时 ${m} 分钟` : `${h} 小时`;
});

/** 结果视图标题：创建 vs 修改新增账号。 */
const resultHeading = computed(() =>
  createdIsUpdate.value ? "面试已更新" : "面试工坊已创建",
);

function onDefaultSlotChange() {
  const next = Math.max(1, Math.round(Number(form.slotMinutes) || 20));
  form.slotMinutes = next;
  for (const c of form.candidates) c.slotMinutes = next;
}

function pad2(n: number) {
  return String(n).padStart(2, "0");
}

function fmtDateTime(d: Date): string {
  return `${d.getFullYear()}-${pad2(d.getMonth() + 1)}-${pad2(d.getDate())} ${pad2(d.getHours())}:${pad2(d.getMinutes())}:00`;
}

function parseFormDateTime(raw: string): Date | null {
  const s = String(raw || "").trim();
  if (!s) return null;
  const d = new Date(s.replace(" ", "T"));
  return Number.isNaN(d.getTime()) ? null : d;
}

/** 账号默认有效至：面试结束时刻再留 24 小时缓冲，避免面试日之前就过期。 */
function defaultExpiresAt(startRaw: string, durationMin: number): string {
  const start = parseFormDateTime(startRaw) || new Date();
  const mins = Math.max(1, Math.round(Number(durationMin) || 60));
  const exp = new Date(
    start.getTime() + mins * 60 * 1000 + 24 * 60 * 60 * 1000,
  );
  return fmtDateTime(exp);
}

let syncingExpires = false;

function syncExpiresIfNeeded() {
  if (expiresTouched.value) return;
  if (!form.startTime) return;
  syncingExpires = true;
  form.expiresAt = defaultExpiresAt(form.startTime, totalDurationMinutes.value);
  queueMicrotask(() => {
    syncingExpires = false;
  });
}

function onExpiresManual() {
  if (syncingExpires) return;
  expiresTouched.value = true;
}

function initDefaults() {
  const now = new Date();
  const next = new Date(now.getTime() + 5 * 60 * 1000);
  next.setMinutes(Math.ceil(next.getMinutes() / 5) * 5, 0, 0);

  form.title = "";
  form.startTime = fmtDateTime(next);
  form.durationMinutes = 20;
  form.candidates = [];
  form.slotMinutes = 20;
  form.overtimePolicy = "remind";
  form.maxJoins = 1;
  expiresTouched.value = false;
  form.expiresAt = defaultExpiresAt(form.startTime, 20);
  candidateInput.value = "";
  createdResult.value = null;
  createdIsUpdate.value = false;
}

async function fillFromMeeting(m: MeetingVo) {
  initDefaults();
  form.title = m.title || "";
  const start = m.startTime ? new Date(m.startTime) : null;
  if (start && !Number.isNaN(start.getTime())) form.startTime = fmtDateTime(start);
  form.durationMinutes = Math.max(1, Number(m.durationMinutes) || 20);
  form.expiresAt = defaultExpiresAt(form.startTime, form.durationMinutes);

  // 载入既有面试者名单，供增删、改时长与重排。
  try {
    const res = await getInterviewQueue(Number(m.id));
    const items = res.data?.items || [];
    form.candidates = items.map((it) => ({
      userId: it.userId,
      name: it.candidateName || it.username,
      slotMinutes: it.slotMinutes || 20,
    }));
  } catch {
    form.candidates = [];
  }
}

watch(
  () => props.modelValue,
  (open) => {
    if (!open) return;
    if (props.meeting && props.meeting.kind === "interview") {
      void fillFromMeeting(props.meeting);
    } else {
      initDefaults();
    }
  },
);

watch(
  () => [form.startTime, totalDurationMinutes.value] as const,
  () => {
    form.durationMinutes = totalDurationMinutes.value;
    syncExpiresIfNeeded();
  },
);

function disabledPastDate(date: Date) {
  const today = new Date();
  today.setHours(0, 0, 0, 0);
  return date.getTime() < today.getTime();
}

function splitNames(raw: string): string[] {
  return raw
    .split(/[,，、;；\r\n\t]+/)
    .map((s) => s.trim().replace(/^["']|["']$/g, ""))
    .filter((s) => s && !/^(姓名|名字|name)$/i.test(s));
}

function pushNames(names: string[]): number {
  let added = 0;
  const defaultSlot = Math.max(1, Math.round(Number(form.slotMinutes) || 30));
  for (const name of names) {
    if (form.candidates.length >= MAX_CANDIDATES) {
      ElMessage.warning(`单次最多添加 ${MAX_CANDIDATES} 位面试者`);
      break;
    }
    form.candidates.push({
      name: name.slice(0, 32),
      slotMinutes: defaultSlot,
    });
    added++;
  }
  return added;
}

function addCandidates() {
  const raw = (candidateInputEl.value?.value ?? candidateInput.value).trim();
  if (!raw) {
    ElMessage.warning("请先输入面试者姓名");
    candidateInputEl.value?.focus();
    return;
  }
  pushNames(splitNames(raw));
  candidateInput.value = "";
  if (candidateInputEl.value) candidateInputEl.value.value = "";
  candidateInputEl.value?.focus();
}

function onCandidateEnter(e: KeyboardEvent) {
  if (e.isComposing) return;
  e.preventDefault();
  addCandidates();
}

function onCandidatePaste(e: ClipboardEvent) {
  const text = e.clipboardData?.getData("text") || "";
  if (!/[\r\n]/.test(text)) return;
  e.preventDefault();
  const added = pushNames(splitNames(text));
  if (added) ElMessage.success(`已批量添加 ${added} 位面试者`);
}

async function onImportFile(e: Event) {
  const input = e.target as HTMLInputElement;
  const file = input.files?.[0];
  input.value = "";
  if (!file) return;
  if (file.size > 256 * 1024) {
    ElMessage.warning("名单文件过大，请控制在 256KB 以内");
    return;
  }
  const text = await file.text();
  const names = text
    .split(/\r?\n/)
    .map((line) => line.split(/[,，\t]/)[0] || "")
    .flatMap((cell) => splitNames(cell));
  if (!names.length) {
    ElMessage.warning("未在文件中识别到姓名，请每行填写一个姓名");
    return;
  }
  const added = pushNames(names);
  if (added) ElMessage.success(`已从名单导入 ${added} 位面试者`);
}

function removeCandidate(idx: number) {
  form.candidates.splice(idx, 1);
}

let dragFrom = -1;
function onChipDragStart(idx: number, e: DragEvent) {
  dragFrom = idx;
  e.dataTransfer?.setData("text/plain", String(idx));
}
function onChipDrop(toIdx: number) {
  const from = dragFrom;
  dragFrom = -1;
  if (from < 0 || from === toIdx) return;
  const next = [...form.candidates];
  const [item] = next.splice(from, 1);
  next.splice(toIdx, 0, item);
  form.candidates = next;
}

async function handleSubmit() {
  if ((candidateInputEl.value?.value ?? candidateInput.value).trim())
    addCandidates();
  const title = form.title.trim();
  if (!title) {
    ElMessage.warning("请输入会议名称");
    return;
  }
  if (!form.startTime) {
    ElMessage.warning("请选择开始时间");
    return;
  }
  if (!form.candidates.length) {
    ElMessage.warning("请至少添加一位面试者姓名");
    return;
  }
  const maxJoins = Math.max(
    1,
    Math.min(100, Math.round(Number(form.maxJoins) || 1)),
  );
  if (!isEdit.value) {
    if (!form.expiresAt) {
      ElMessage.warning("请选择账号截止期限");
      return;
    }
    const startAt = parseFormDateTime(form.startTime);
    const expiresAt = parseFormDateTime(form.expiresAt);
    if (!expiresAt || expiresAt.getTime() <= Date.now()) {
      ElMessage.warning("账号截止期限必须晚于当前时间");
      return;
    }
    if (startAt) {
      const meetingEnd =
        startAt.getTime() +
        Math.max(1, Math.round(Number(form.durationMinutes) || 60)) * 60 * 1000;
      if (expiresAt.getTime() < meetingEnd) {
        ElMessage.warning("账号截止期限不能早于面试结束时间");
        return;
      }
    }
  }

  submitting.value = true;
  try {
    if (isEdit.value && props.meeting) {
      const res = await updateInterviewRoster(Number(props.meeting.id), {
        title,
        startTime: form.startTime,
        items: form.candidates.map((c) => ({
          userId: c.userId ?? 0,
          name: c.name,
          slotMinutes: Math.max(
            1,
            Math.min(240, Math.round(Number(c.slotMinutes) || 20)),
          ),
        })),
      });
      emit("created");
      const data = res.data;
      if (data && data.accounts.length) {
        createdIsUpdate.value = true;
        createdResult.value = {
          meetingId: data.meetingId,
          meetingNo: props.meeting.meetingNo || "",
          title: data.title,
          startTime: data.startTime,
          durationMinutes: data.durationMinutes,
          accounts: data.accounts,
        };
        ElMessage.success(`面试已更新，新增 ${data.accounts.length} 个面试账号`);
      } else {
        ElMessage.success("面试已更新");
        close();
      }
      return;
    }
    const slotMinutes = Math.max(
      1,
      Math.min(240, Math.round(Number(form.slotMinutes) || 30)),
    );
    const res = await createInterviewRoom({
      title,
      startTime: form.startTime,
      durationMinutes: form.durationMinutes,
      candidates: form.candidates.map((c) => c.name),
      candidateSlotMinutes: form.candidates.map((c) =>
        Math.max(
          1,
          Math.min(240, Math.round(Number(c.slotMinutes) || slotMinutes)),
        ),
      ),
      slotMinutes,
      overtimePolicy: form.overtimePolicy,
      maxJoins,
      expiresAt: form.expiresAt,
      cloudRecord: true,
    });
    if (res.data) {
      createdResult.value = res.data;
      emit("created", res.data);
      ElMessage.success(
        `面试工坊已创建，共生成 ${res.data.accounts.length} 个面试账号`,
      );
    }
  } finally {
    submitting.value = false;
  }
}

function overtimePolicyLabel(p?: string) {
  return p === "force" ? "超时强制退出" : "超时提醒";
}

function buildAccountText(acc: InterviewAccountVo): string {
  const r = createdResult.value;
  return [
    `【卫通会议 · 面试邀请】`,
    `面试主题：${r?.title || ""}`,
    `会议号：${r?.meetingNo ? formatMeetingNo(r.meetingNo) : "待同步"}`,
    `面试时间：${r?.startTime || ""}`,
    `面试者：${acc.candidateName}`,
    `登录用户名：${acc.username}`,
    `登录密码：${acc.password}`,
    `本轮面试时长：${acc.slotMinutes || "—"} 分钟（${overtimePolicyLabel(acc.overtimePolicy)}）`,
    `可开会次数：${acc.maxJoins} 次`,
    `账号有效期至：${acc.expiresAt}`,
  ].join("\n");
}

async function copyOneAccount(acc: InterviewAccountVo) {
  await copyText(buildAccountText(acc));
  ElMessage.success(`已复制 ${acc.candidateName} 的面试登录信息`);
}

async function copyAllAccounts() {
  if (!createdResult.value) return;
  const all = createdResult.value.accounts
    .map(buildAccountText)
    .join("\n\n────────────────\n\n");
  await copyText(all);
  ElMessage.success("已复制全部面试者登录凭证");
}

function resetToForm() {
  initDefaults();
}

function close() {
  emit("update:modelValue", false);
}
</script>

<style scoped>
.iv-modal {
  width: 600px;
  max-width: calc(100vw - 32px);
}
.iv-modal.is-result {
  width: min(960px, calc(100vw - 32px));
}

.iv-body {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.form-row-2 {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

.form-row-2 .form-group-modal {
  margin-bottom: 0;
}

.iv-body .form-group-modal {
  margin-bottom: 0;
}

.iv-picker,
.iv-body :deep(.el-date-editor.el-input) {
  width: 100% !important;
}

.iv-picker :deep(.el-input__wrapper) {
  height: 38px;
  border-radius: 8px;
}

.form-select {
  width: 100%;
  height: 38px;
  padding: 0 12px;
  border: 1px solid var(--border-color);
  border-radius: 8px;
  background: var(--bg-input);
  color: var(--text-primary);
  font-size: 13px;
  outline: none;
}

.form-select:focus {
  border-color: var(--primary);
}

.required {
  color: #ef4444;
}

.iv-add-row {
  display: flex;
  gap: 8px;
}

.iv-add-row input {
  flex: 1;
  min-width: 0;
}

.iv-add-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 0 14px;
  height: 38px;
  border-radius: 8px;
  border: 1px solid var(--border-color);
  background: var(--bg-soft);
  color: var(--text-primary);
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;
  flex-shrink: 0;
}

.iv-add-btn:hover {
  border-color: var(--primary);
  color: var(--primary-text);
}

.iv-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 10px;
}

.iv-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  border-radius: 999px;
  background: var(--primary-soft);
  color: var(--primary-text);
  font-size: 13px;
  font-weight: 500;
}

.iv-duration-ro {
  display: flex;
  flex-direction: column;
  justify-content: center;
  min-height: 38px;
  padding: 6px 12px;
  border-radius: 10px;
  border: 1px solid var(--border-color);
  background: var(--bg-soft);
  font-size: 14px;
  font-weight: 600;
  color: var(--text-primary);
  box-sizing: border-box;
}

.iv-chip-slot {
  border-radius: 12px;
  padding-right: 6px;
  cursor: grab;
}
.iv-chip-ord {
  min-width: 1.1em;
  font-variant-numeric: tabular-nums;
  opacity: 0.75;
}

.iv-chip-slot-lab {
  display: inline-flex;
  margin: 0;
}

.iv-chip-slot-sel {
  height: 22px;
  border: 1px solid color-mix(in srgb, var(--primary-text) 25%, transparent);
  border-radius: 8px;
  background: color-mix(in srgb, #fff 55%, transparent);
  color: inherit;
  font-size: 12px;
  padding: 0 4px;
  max-width: 72px;
}

.iv-chip-del {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  border: 0;
  border-radius: 50%;
  background: transparent;
  color: inherit;
  cursor: pointer;
  padding: 0;
}

.iv-chip-del:hover {
  background: rgba(15, 23, 42, 0.12);
}

.iv-summary {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 14px 16px;
  border-radius: 10px;
  background: var(--bg-soft);
  border: 1px solid var(--border-color);
  flex-wrap: wrap;
}

.iv-sum-title {
  font-size: 15px;
  font-weight: 700;
  color: var(--text-primary);
  margin-bottom: 4px;
}

.iv-sum-meta {
  display: flex;
  align-items: center;
  gap: 14px;
  font-size: 12px;
  color: var(--text-secondary);
  flex-wrap: wrap;
}

.iv-sum-meta i {
  margin-right: 4px;
}

.iv-copy-all {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 34px;
  padding: 0 14px;
  border-radius: 8px;
  border: 0;
  background: var(--primary);
  color: #ffffff;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
}

.iv-table-wrap {
  max-height: min(420px, 52vh);
  overflow-x: hidden;
  overflow-y: auto;
  border: 1px solid var(--border-color);
  border-radius: 10px;
}

.iv-table {
  width: 100%;
  table-layout: fixed;
  border-collapse: collapse;
  font-size: 13px;
}

.iv-table th,
.iv-table td {
  padding: 10px 12px;
  text-align: left;
  border-bottom: 1px solid var(--border-color);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.iv-table th:nth-child(1),
.iv-table td:nth-child(1) {
  width: 12%;
}
.iv-table th:nth-child(2),
.iv-table td:nth-child(2) {
  width: 17%;
}
.iv-table th:nth-child(3),
.iv-table td:nth-child(3) {
  width: 15%;
}
.iv-table th:nth-child(4),
.iv-table td:nth-child(4) {
  width: 8%;
}
.iv-table th:nth-child(5),
.iv-table td:nth-child(5) {
  width: 8%;
}
.iv-table th:nth-child(6),
.iv-table td:nth-child(6) {
  width: 25%;
}
.iv-table th:nth-child(7),
.iv-table td:nth-child(7) {
  width: 15%;
}

.iv-table th {
  background: var(--bg-soft);
  color: var(--text-secondary);
  font-weight: 600;
  font-size: 12px;
}

.iv-table tr:last-child td {
  border-bottom: 0;
}

.iv-td-name {
  font-weight: 600;
  color: var(--text-primary);
}

.iv-td-mono {
  font-family: "SFMono-Regular", ui-monospace, Menlo, Consolas, monospace;
  font-variant-numeric: tabular-nums;
  color: var(--text-primary);
}

.iv-col-act {
  text-align: right !important;
}

.iv-mini-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 4px 10px;
  border-radius: 6px;
  border: 1px solid var(--border-color);
  background: var(--bg-card);
  color: var(--text-primary);
  font-size: 12px;
  cursor: pointer;
}

.iv-mini-btn:hover {
  border-color: var(--primary);
  color: var(--primary-text);
}

@media (max-width: 600px) {
  .form-row-2 {
    grid-template-columns: 1fr;
  }
}
</style>
