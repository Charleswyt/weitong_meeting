<template>
  <div
    v-if="shown.enabled && label"
    class="wm"
    :class="'wm-' + shown.layout"
    aria-hidden="true"
  >
    <span v-for="n in copies" :key="n">{{ label }}</span>
  </div>
  <el-dialog
    :model-value="open"
    title="会议水印"
    width="min(440px, calc(100vw - 28px))"
    append-to-body
    @update:model-value="(v: boolean) => !v && emit('close')"
  >
    <p class="wm-note">保存后，这场会里的其他人会看到同一份水印。云端会议服务还是旧版时，对方暂时看不到。</p>
    <label class="wm-row">
      <span>显示水印</span>
      <input v-model="draft.enabled" type="checkbox" />
    </label>
    <label class="wm-field">
      <span>内容</span>
      <input v-model="draft.text" type="text" maxlength="40" :placeholder="fallback || '例如 内部会议'" />
    </label>
    <div class="wm-field">
      <span>布局</span>
      <div class="wm-layouts">
        <button
          v-for="item in layouts"
          :key="item.id"
          type="button"
          :class="{ on: draft.layout === item.id }"
          @click="draft.layout = item.id"
        >{{ item.label }}</button>
      </div>
    </div>
    <template #footer>
      <el-button @click="emit('close')">取消</el-button>
      <el-button type="primary" @click="apply">保存</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, reactive, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { useMeetingWatermark, type WatermarkLayout } from '@/utils/meetingWatermark'

const props = defineProps<{
  open: boolean
  fallback?: string
  shared?: { enabled: boolean; text: string; layout: WatermarkLayout } | null
}>()
const emit = defineEmits<{
  (e: 'close'): void
  (e: 'apply', prefs: { enabled: boolean; text: string; layout: WatermarkLayout }): void
}>()

const { prefs, save } = useMeetingWatermark()
const draft = reactive({
  enabled: prefs.value.enabled,
  text: prefs.value.text,
  layout: prefs.value.layout as WatermarkLayout,
})

const layouts: Array<{ id: WatermarkLayout; label: string }> = [
  { id: 'br', label: '右下角' },
  { id: 'center', label: '画面中央' },
  { id: 'tile', label: '平铺' },
  { id: 'diagonal', label: '斜向重复' },
]

watch(
  () => props.open,
  (on) => {
    if (!on) return
    draft.enabled = prefs.value.enabled
    draft.text = prefs.value.text
    draft.layout = prefs.value.layout
  },
)

const shown = computed(() => props.shared ?? prefs.value)
const label = computed(() => shown.value.text.trim() || props.fallback?.trim() || '')
const copies = computed(() => (shown.value.layout === 'tile' || shown.value.layout === 'diagonal' ? 18 : 1))

function apply() {
  const next = { enabled: draft.enabled, text: draft.text.trim(), layout: draft.layout }
  save(next)
  emit('apply', { ...prefs.value })
  emit('close')
  if (next.enabled && next.text) ElMessage.success('水印已保存')
  else if (next.enabled) ElMessage.warning('已保存，请填写水印内容后才会显示')
  else ElMessage.success('已保存（水印未开启显示）')
}
</script>

<style scoped>
.wm {
  position: absolute;
  inset: 0;
  z-index: 30;
  pointer-events: none;
  overflow: hidden;
  color: #fff;
  font-size: 15px;
  font-weight: 700;
  letter-spacing: 0.06em;
}
.wm span {
  padding: 4px 10px;
  border-radius: 6px;
  background: rgba(15, 23, 42, 0.42);
  text-shadow: 0 1px 2px rgba(0, 0, 0, 0.65);
}
.wm-br {
  display: flex;
  align-items: flex-end;
  justify-content: flex-end;
  padding: 18px 22px;
}
.wm-center {
  display: flex;
  align-items: center;
  justify-content: center;
}
.wm-center span {
  font-size: 28px;
  padding: 8px 16px;
  background: rgba(15, 23, 42, 0.5);
}
.wm-tile,
.wm-diagonal {
  display: flex;
  flex-wrap: wrap;
  align-content: space-around;
  justify-content: space-around;
  gap: 28px 48px;
  padding: 24px;
  opacity: 0.42;
}
.wm-diagonal {
  transform: rotate(-22deg) scale(1.25);
}
.wm-note {
  margin: 0 0 14px;
  font-size: 13px;
  line-height: 1.55;
  color: var(--text-secondary);
}
.wm-row,
.wm-field {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
  font-size: 13px;
  color: var(--text-primary);
}
.wm-field { align-items: flex-start; flex-direction: column; }
.wm-field input {
  width: 100%;
  height: 34px;
  padding: 0 10px;
  border: 1px solid var(--border-color);
  border-radius: 8px;
  background: var(--bg-input);
  color: var(--text-primary);
  outline: none;
}
.wm-layouts { display: flex; flex-wrap: wrap; gap: 8px; }
.wm-layouts button {
  height: 30px;
  padding: 0 12px;
  border-radius: 999px;
  border: 1px solid var(--border-color);
  background: transparent;
  color: var(--text-secondary);
  cursor: pointer;
}
.wm-layouts button.on {
  background: var(--primary-soft);
  color: var(--primary-text);
  border-color: transparent;
}
</style>
