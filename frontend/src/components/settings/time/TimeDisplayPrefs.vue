<template>
  <div class="tz-prefs">
    <div
      v-for="item in items"
      :key="item.key"
      class="setting-row"
    >
      <div class="setting-left">
        <span class="setting-label">{{ item.label }}</span>
        <span class="setting-desc">{{ item.desc }}</span>
      </div>
      <div class="setting-right">
        <button
          type="button"
          class="toggle-switch"
          :class="{ on: prefs[item.key] }"
          :aria-pressed="prefs[item.key]"
          :aria-label="item.label"
          @click="emit('update', item.key, !prefs[item.key])"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { TimeDisplayPrefs } from '@/utils/timeSettings'

defineProps<{
  prefs: TimeDisplayPrefs
}>()

const emit = defineEmits<{
  update: [key: keyof TimeDisplayPrefs, value: boolean]
}>()

const items: {
  key: keyof TimeDisplayPrefs
  label: string
  desc: string
}[] = [
  { key: 'hour24', label: '24小时制', desc: '关闭后使用上午/下午显示' },
  { key: 'showSeconds', label: '显示秒', desc: '时钟数字精确到秒并每秒刷新' },
  { key: 'showDate', label: '显示日期', desc: '卡片底部显示日期与星期' },
  { key: 'showOffset', label: '显示时区偏移', desc: '展示当前 UTC 偏移（含夏令时）' },
  { key: 'showRelative', label: '显示相对时差', desc: '相对北京本地时间的时差说明' },
]
</script>

<style scoped>
.tz-prefs {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 24px;
}
.setting-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 14px 0;
  border-bottom: 1px solid var(--border-soft);
}
.setting-left {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}
.setting-label {
  font-size: 14px;
  font-weight: 500;
  color: var(--text-primary);
}
.setting-desc {
  font-size: 12.5px;
  color: var(--text-muted);
  line-height: 1.4;
}
.setting-right {
  flex-shrink: 0;
}
.toggle-switch {
  position: relative;
  width: 40px;
  height: 22px;
  border: 0;
  border-radius: 999px;
  background: #cbd5e1;
  cursor: pointer;
  padding: 0;
  transition: background 0.16s;
}
.toggle-switch::after {
  content: '';
  position: absolute;
  top: 2px;
  left: 2px;
  width: 18px;
  height: 18px;
  border-radius: 50%;
  background: #fff;
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.15);
  transition: left 0.16s;
}
.toggle-switch.on {
  background: var(--primary);
}
.toggle-switch.on::after {
  left: 20px;
}
@media (max-width: 767px) {
  .tz-prefs {
    grid-template-columns: 1fr;
  }
}
</style>
