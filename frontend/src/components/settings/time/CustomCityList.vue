<template>
  <section class="tz-custom">
    <div class="tz-custom-bar">
      <div class="tz-search-wrap">
        <i class="ri-search-line tz-search-ic" aria-hidden="true" />
        <input
          v-model="query"
          class="tz-search"
          type="search"
          placeholder="请输入国家/城市/时区"
          autocomplete="off"
          @focus="open = true"
          @input="open = true"
        />
        <div v-if="open && query.trim() && results.length" class="tz-suggest">
          <button
            v-for="r in results"
            :key="r.timeZone + r.id"
            type="button"
            class="tz-suggest-item"
            @mousedown.prevent="pick(r)"
          >
            <span class="tz-suggest-main">
              <strong>
                {{ r.name }}
                <small v-if="r.nameEn">{{ r.nameEn }}</small>
              </strong>
              <em>{{ r.country ? `${r.country} · ` : "" }}{{ r.timeZone }}</em>
            </span>
            <span class="tz-suggest-time">{{
              formatClockTime(date, r.timeZone, prefs)
            }}</span>
          </button>
        </div>
        <p
          v-else-if="open && query.trim() && !results.length"
          class="tz-suggest-empty"
        >
          没有匹配的城市或时区
        </p>
      </div>
      <button
        type="button"
        class="tz-add-btn"
        :disabled="!pending"
        @click="addPending"
      >
        <i class="ri-add-line" />添加城市
      </button>
    </div>

    <ul v-if="cities.length" class="tz-list">
      <li
        v-for="(c, index) in cities"
        :key="c.id"
        class="tz-row"
        :class="{ 'is-dragging': dragIndex === index }"
        draggable="true"
        @dragstart="onDragStart(index, $event)"
        @dragover.prevent
        @drop="onDrop(index)"
        @dragend="dragIndex = -1"
      >
        <div class="tz-row-main">
          <i class="ri-draggable tz-drag" title="拖拽排序" />
          <template v-if="renameId === c.id">
            <input
              ref="renameInput"
              v-model="renameDraft"
              class="tz-rename"
              maxlength="24"
              @keydown.enter="commitRename(c)"
              @keydown.esc="renameId = ''"
              @blur="commitRename(c)"
            />
          </template>
          <template v-else>
            <strong>{{ c.name }}</strong>
            <span class="tz-row-zone">{{ c.timeZone }}</span>
            <span class="tz-row-time">{{
              formatClockTime(date, c.timeZone, prefs)
            }}</span>
          </template>
        </div>
        <div class="tz-row-actions">
          <button
            type="button"
            class="tz-icon-btn"
            :class="{ on: c.pinned }"
            title="置顶"
            @click="emit('pin', c.id)"
          >
            <i class="ri-pushpin-line" />
          </button>
          <button
            type="button"
            class="tz-icon-btn"
            title="上移"
            :disabled="index === 0"
            @click="emit('move', c.id, -1)"
          >
            <i class="ri-arrow-up-s-line" />
          </button>
          <button
            type="button"
            class="tz-icon-btn"
            title="下移"
            :disabled="index === cities.length - 1"
            @click="emit('move', c.id, 1)"
          >
            <i class="ri-arrow-down-s-line" />
          </button>
          <button
            type="button"
            class="tz-icon-btn"
            title="重命名"
            @click="startRename(c)"
          >
            <i class="ri-pencil-line" />
          </button>
          <button
            type="button"
            class="tz-icon-btn danger"
            title="删除"
            @click="emit('remove', c.id)"
          >
            <i class="ri-delete-bin-line" />
          </button>
        </div>
      </li>
    </ul>
    <p v-else class="tz-empty">还没有自定义城市，搜索后添加即可</p>

    <button type="button" class="tz-reset" @click="emit('reset')">
      恢复默认城市
    </button>
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, ref } from "vue";
import {
  FEATURED_CITIES,
  formatClockTime,
  searchCityCatalog,
  type TimeCity,
  type TimeDisplayPrefs,
} from "@/utils/timeSettings";

const props = defineProps<{
  cities: TimeCity[];
  now: number;
  prefs: TimeDisplayPrefs;
}>();

const emit = defineEmits<{
  add: [city: TimeCity];
  remove: [id: string];
  rename: [id: string, name: string];
  pin: [id: string];
  move: [id: string, delta: number];
  reorder: [from: number, to: number];
  reset: [];
}>();

const query = ref("");
const open = ref(false);
const pending = ref<TimeCity | null>(null);
const renameId = ref("");
const renameDraft = ref("");
const renameInput = ref<HTMLInputElement | null>(null);
const dragIndex = ref(-1);

const date = computed(() => new Date(props.now));
const usedZones = computed(() => {
  const set = new Set(props.cities.map((c) => c.timeZone));
  for (const c of FEATURED_CITIES) set.add(c.timeZone);
  return set;
});
const results = computed(() =>
  searchCityCatalog(query.value).filter(
    (c) => !usedZones.value.has(c.timeZone),
  ),
);

function pick(c: TimeCity) {
  pending.value = { ...c, id: `custom-${c.timeZone}` };
  query.value = `${c.name} ${c.timeZone}`;
  open.value = false;
}

function addPending() {
  if (!pending.value) return;
  if (usedZones.value.has(pending.value.timeZone)) return;
  emit("add", { ...pending.value });
  pending.value = null;
  query.value = "";
}

function startRename(c: TimeCity) {
  renameId.value = c.id;
  renameDraft.value = c.name;
  void nextTick(() => renameInput.value?.focus());
}

function commitRename(c: TimeCity) {
  if (renameId.value !== c.id) return;
  const name = renameDraft.value.trim();
  renameId.value = "";
  if (name && name !== c.name) emit("rename", c.id, name);
}

function onDragStart(index: number, e: DragEvent) {
  dragIndex.value = index;
  e.dataTransfer?.setData("text/plain", String(index));
  if (e.dataTransfer) e.dataTransfer.effectAllowed = "move";
}

function onDrop(to: number) {
  const from = dragIndex.value;
  dragIndex.value = -1;
  if (from < 0 || from === to) return;
  emit("reorder", from, to);
}
</script>

<style scoped>
.tz-custom {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.tz-custom-bar {
  display: flex;
  gap: 10px;
  align-items: stretch;
}
.tz-search-wrap {
  position: relative;
  flex: 1;
  min-width: 0;
}
.tz-search-ic {
  position: absolute;
  left: 12px;
  top: 50%;
  transform: translateY(-50%);
  color: var(--text-muted);
  font-size: 15px;
  pointer-events: none;
}
.tz-search {
  width: 100%;
  height: 40px;
  padding: 0 12px 0 36px;
  border: 1px solid var(--border-color);
  border-radius: 11px;
  background: var(--bg-card);
  color: var(--text-primary);
  font-size: 13.5px;
  outline: none;
  box-sizing: border-box;
}
.tz-search:focus {
  border-color: var(--primary);
}
.tz-suggest,
.tz-suggest-empty {
  position: absolute;
  left: 0;
  right: 0;
  top: calc(100% + 4px);
  z-index: 5;
  margin: 0;
  padding: 6px;
  border-radius: 11px;
  border: 1px solid var(--border-color);
  background: var(--bg-card);
  box-shadow: 0 8px 24px rgba(15, 23, 42, 0.08);
}
.tz-suggest-empty {
  padding: 12px;
  font-size: 13px;
  color: var(--text-muted);
}
.tz-suggest-item {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 8px 10px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  cursor: pointer;
  text-align: left;
}
.tz-suggest-item:hover {
  background: var(--bg-hover);
}
.tz-suggest-main {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}
.tz-suggest-main strong {
  font-size: 13.5px;
  color: var(--text-primary);
  display: inline-flex;
  align-items: baseline;
  gap: 6px;
}
.tz-suggest-main strong small {
  font-size: 12px;
  font-weight: 500;
  color: var(--text-muted);
}
.tz-suggest-main em {
  font-style: normal;
  font-size: 12px;
  color: var(--text-muted);
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}
.tz-suggest-time {
  font-size: 13px;
  font-variant-numeric: tabular-nums;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  color: var(--primary-text, var(--primary));
  flex-shrink: 0;
}
.tz-add-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 40px;
  padding: 0 16px;
  border: 0;
  border-radius: 11px;
  background: var(--primary);
  color: #fff;
  font-size: 13.5px;
  font-weight: 500;
  cursor: pointer;
  white-space: nowrap;
}
.tz-add-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}
.tz-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.tz-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 12px;
  border-radius: 12px;
  background: var(--bg-card);
  border: 1px solid var(--border-soft);
}
.tz-row.is-dragging {
  opacity: 0.55;
}
.tz-row-main {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  flex: 1;
}
.tz-drag {
  color: var(--text-muted);
  cursor: grab;
  font-size: 16px;
}
.tz-row-main strong {
  font-size: 13.5px;
  color: var(--text-primary);
}
.tz-row-zone {
  font-size: 12px;
  color: var(--text-muted);
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}
.tz-row-time {
  margin-left: auto;
  font-size: 13px;
  font-variant-numeric: tabular-nums;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  color: var(--text-secondary);
}
.tz-rename {
  height: 30px;
  min-width: 120px;
  padding: 0 8px;
  border: 1px solid var(--primary);
  border-radius: 8px;
  font-size: 13px;
}
.tz-row-actions {
  display: inline-flex;
  gap: 2px;
  flex-shrink: 0;
}
.tz-icon-btn {
  width: 30px;
  height: 30px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--text-secondary);
  cursor: pointer;
}
.tz-icon-btn:hover:not(:disabled) {
  background: var(--bg-hover);
  color: var(--primary-text, var(--primary));
}
.tz-icon-btn.on {
  color: var(--primary-text, var(--primary));
  background: var(--primary-soft);
}
.tz-icon-btn.danger:hover:not(:disabled) {
  color: var(--danger-text);
  background: var(--danger-bg);
}
.tz-icon-btn:disabled {
  opacity: 0.35;
  cursor: default;
}
.tz-empty {
  margin: 0;
  padding: 16px;
  text-align: center;
  font-size: 13px;
  color: var(--text-muted);
  background: var(--bg-soft);
  border-radius: 12px;
}
.tz-reset {
  align-self: flex-start;
  border: 0;
  background: transparent;
  color: var(--text-muted);
  font-size: 13px;
  cursor: pointer;
  padding: 4px 0;
}
.tz-reset:hover {
  color: var(--primary-text, var(--primary));
}
@media (max-width: 640px) {
  .tz-custom-bar {
    flex-direction: column;
  }
  .tz-row {
    flex-wrap: wrap;
  }
  .tz-row-time {
    margin-left: 0;
  }
}
</style>
