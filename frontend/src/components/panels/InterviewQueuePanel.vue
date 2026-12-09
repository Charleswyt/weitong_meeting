<template>
  <aside class="ivq">
    <header class="ivq-head">
      <span class="ivq-title">面试排队</span>
      <span class="ivq-pill">{{ rows.length }} 人</span>
      <span class="ivq-pill">{{ totalLabel }}</span>
      <button class="ivq-icon" @click="$emit('close')">
        <i class="ri-close-line" />
      </button>
    </header>

    <ul v-if="rows.length" class="ivq-list">
      <li
        v-for="(row, idx) in rows"
        :key="row.userId"
        class="ivq-row"
        :class="{ dragging: dragIndex === idx, active: row.sessionStatus === 'active' }"
        draggable="true"
        @dragstart="onDragStart(idx, $event)"
        @dragover.prevent
        @drop="onDrop(idx)"
        @dragend="dragIndex = -1"
      >
        <i class="ri-draggable ivq-grip" />
        <span class="ivq-ord">{{ idx + 1 }}</span>
        <div class="ivq-main">
          <div class="ivq-name">
            {{ row.candidateName || row.username }}
            <span class="ivq-status" :class="'is-' + row.sessionStatus">{{
              statusLabel(row.sessionStatus)
            }}</span>
          </div>
          <div class="ivq-time">{{ row.plannedStart }}–{{ row.plannedEnd }}</div>
        </div>
        <label class="ivq-slot">
          <select v-model.number="row.slotMinutes" @change="onSlotChange">
            <option v-for="opt in slotOptions" :key="opt" :value="opt">
              {{ opt }} 分
            </option>
          </select>
        </label>
      </li>
    </ul>
    <div v-else class="ivq-empty">
      <i class="ri-user-search-line" />
      <span>本场暂无面试者</span>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { ref, computed, watch } from "vue";
import type {
  InterviewQueueItemVo,
  InterviewQueueRes,
  InterviewQueueUpdateItem,
} from "@/api/meeting";

const props = defineProps<{ queue: InterviewQueueRes | null }>();
const emit = defineEmits<{
  (e: "close"): void;
  (e: "update", items: InterviewQueueUpdateItem[]): void;
}>();

const slotOptions = [10, 15, 20, 30, 45, 60, 90, 120];
const rows = ref<InterviewQueueItemVo[]>([]);
const dragIndex = ref(-1);

// 队列真源在父级（入会拉取 + WS 广播）：这里只保留一份可编辑副本，避免拖拽后立刻被回推覆盖。
watch(
  () => props.queue,
  (q) => {
    rows.value = (q?.items || []).map((it) => ({ ...it }));
  },
  { immediate: true },
);

const totalLabel = computed(() =>
  formatMinutes(
    props.queue?.durationMinutes ??
      rows.value.reduce((sum, r) => sum + (r.slotMinutes || 0), 0),
  ),
);

function formatMinutes(mins: number): string {
  const m = Math.max(0, Math.round(mins || 0));
  const h = Math.floor(m / 60);
  const mm = m % 60;
  if (h && mm) return `${h} 小时 ${mm} 分钟`;
  if (h) return `${h} 小时`;
  return `${mm} 分钟`;
}

function statusLabel(status: string): string {
  if (status === "active") return "面试中";
  if (status === "admitted") return "已入会";
  return "排队中";
}

function payload(): InterviewQueueUpdateItem[] {
  return rows.value.map((r, i) => ({
    userId: r.userId,
    slotMinutes: r.slotMinutes,
    queueOrder: i + 1,
  }));
}

function onDragStart(idx: number, e: DragEvent) {
  dragIndex.value = idx;
  if (e.dataTransfer) e.dataTransfer.effectAllowed = "move";
}

function onDrop(toIdx: number) {
  const from = dragIndex.value;
  dragIndex.value = -1;
  if (from < 0 || from === toIdx) return;
  const next = rows.value.slice();
  const [moved] = next.splice(from, 1);
  next.splice(toIdx, 0, moved);
  rows.value = next;
  emit("update", payload());
}

function onSlotChange() {
  emit("update", payload());
}
</script>

<style scoped>
.ivq {
  width: 288px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  background: var(--bg-card);
  border-left: 1px solid var(--border-soft);
  min-height: 0;
}
.ivq-head {
  display: flex;
  align-items: center;
  gap: 6px;
  height: 46px;
  padding: 0 14px;
  border-bottom: 1px solid var(--border-soft);
}
.ivq-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-primary);
}
.ivq-pill {
  min-width: 20px;
  padding: 0 6px;
  height: 18px;
  line-height: 18px;
  border-radius: var(--radius-pill);
  background: var(--bg-hover);
  font-size: 12px;
  color: var(--text-tertiary);
  text-align: center;
}
.ivq-icon {
  margin-left: auto;
  width: 24px;
  height: 24px;
  border: 0;
  background: transparent;
  color: var(--text-muted);
  cursor: pointer;
  font-size: 14px;
  border-radius: 6px;
}
.ivq-icon:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
}

.ivq-list {
  flex: 1;
  margin: 0;
  padding: 8px;
  list-style: none;
  overflow-y: auto;
  min-height: 0;
}
.ivq-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  border: 1px solid var(--border-soft);
  border-radius: var(--radius);
  background: var(--bg-card);
}
.ivq-row + .ivq-row {
  margin-top: 6px;
}
.ivq-row.active {
  border-color: var(--primary);
  background: var(--primary-soft);
}
.ivq-row.dragging {
  opacity: 0.5;
}
.ivq-grip {
  flex-shrink: 0;
  color: var(--text-muted);
  cursor: grab;
  font-size: 15px;
}
.ivq-ord {
  flex-shrink: 0;
  width: 20px;
  height: 20px;
  line-height: 20px;
  text-align: center;
  border-radius: 50%;
  background: var(--bg-hover);
  font-size: 12px;
  color: var(--text-secondary);
}
.ivq-main {
  flex: 1;
  min-width: 0;
}
.ivq-name {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  color: var(--text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.ivq-status {
  flex-shrink: 0;
  padding: 0 6px;
  height: 16px;
  line-height: 16px;
  border-radius: var(--radius-pill);
  font-size: 11px;
  background: var(--bg-hover);
  color: var(--text-tertiary);
}
.ivq-status.is-admitted {
  background: rgba(16, 185, 129, 0.15);
  color: #0f9d6b;
}
.ivq-status.is-active {
  background: rgba(37, 99, 235, 0.15);
  color: var(--primary-text);
}
.ivq-time {
  margin-top: 2px;
  font-size: 11px;
  color: var(--text-muted);
}
.ivq-slot {
  flex-shrink: 0;
}
.ivq-slot select {
  height: 26px;
  padding: 0 6px;
  font-size: 12px;
  border: 1px solid var(--border-color);
  border-radius: 6px;
  background: var(--bg-input);
  color: var(--text-primary);
  outline: none;
  cursor: pointer;
}
.ivq-slot select:focus {
  border-color: var(--primary);
}

.ivq-empty {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 6px;
  font-size: 13px;
  color: var(--text-muted);
}
.ivq-empty i {
  font-size: 28px;
  opacity: 0.6;
}

@media (max-width: 767px) {
  .ivq {
    width: 100%;
  }
}
</style>
