<template>
  <el-dialog
    :model-value="modelValue"
    title="会议中设置"
    width="min(560px, calc(100vw - 28px))"
    @update:model-value="$emit('update:modelValue', $event)"
    @open="syncFromPrefs"
  >
    <el-alert v-if="error" type="error" :closable="false" show-icon style="margin-bottom: 16px">
      <template #title>{{ error }}</template>
    </el-alert>
    <div class="msp-body">
      <el-tabs v-model="tab">
        <el-tab-pane label="设备" name="devices">
      <el-form label-position="top">
        <el-form-item label="摄像头">
          <el-select v-model="cameraDevice" style="width: 100%" @change="apply('video')">
            <el-option value="__default__" :label="defaultDeviceName(devices.cameras, '摄像头')" />
            <el-option v-for="d in namedDevices(devices.cameras)" :key="d.deviceId" :label="labelOf(d, '摄像头')" :value="d.deviceId" />
          </el-select>
        </el-form-item>
        <el-form-item label="麦克风">
          <el-select v-model="micDevice" style="width: 100%" @change="apply('microphone')">
            <el-option value="__default__" :label="defaultDeviceName(devices.microphones, '麦克风')" />
            <el-option v-for="d in namedDevices(devices.microphones)" :key="d.deviceId" :label="labelOf(d, '麦克风')" :value="d.deviceId" />
          </el-select>
        </el-form-item>
        <el-form-item label="扬声器">
          <el-select v-model="speakerDevice" style="width: 100%" @change="apply('speaker')">
            <el-option value="__default__" :label="defaultDeviceName(devices.speakers, '扬声器')" />
            <el-option v-for="d in namedDevices(devices.speakers)" :key="d.deviceId" :label="labelOf(d, '扬声器')" :value="d.deviceId" />
          </el-select>
        </el-form-item>
        <el-form-item label="麦克风音量">
          <el-slider v-model="micVolume" :min="0" :max="100" @change="apply()" />
        </el-form-item>
        <div class="msp-switch-grid">
          <el-form-item label="画质降噪与弱光增强">
            <el-switch v-model="videoEnhance" @change="applyEnhance" />
          </el-form-item>
          <el-form-item label="背景虚化">
            <el-switch v-model="bgBlur" @change="apply('video')" />
          </el-form-item>
          <el-form-item label="人脸增强">
            <el-switch v-model="faceEnabled" :disabled="!faceSupported" @change="applyFace" />
          </el-form-item>
        </div>
      </el-form>
      <div v-if="statusText" class="msp-status" :class="statusClass">{{ statusText }}</div>
      <div v-if="bgBlurNotice" class="msp-note">{{ bgBlurNotice }}</div>
      <div v-if="faceNotice" class="msp-note">{{ faceNotice }}</div>
      <div class="msp-note">切换设备会重启采集。人脸增强作用于发给其他成员的画面。</div>
        </el-tab-pane>
        <el-tab-pane label="视频传输" name="delivery"><VideoDeliverySettings :apply-live="applyLive" /></el-tab-pane>
        <el-tab-pane label="字幕与术语" name="speech" lazy><slot name="speech" /></el-tab-pane>
      </el-tabs>
    </div>
  </el-dialog>
</template>

<script setup lang="ts">
import VideoDeliverySettings from '@/components/VideoDeliverySettings.vue'
import type { VideoKind, VideoDelivery } from '@/utils/videoDelivery'
import { ref } from 'vue'
import { useMediaSettings, type MeetingMediaChange } from '@/composables/useMediaSettings'
import { useFaceEnhancement } from '@/composables/useFaceEnhancement'

defineProps<{ modelValue: boolean; applyLive?: (kind: VideoKind, value: VideoDelivery) => Promise<boolean> }>()
const emit = defineEmits<{ (e: 'update:modelValue', v: boolean): void; (e: 'changed', changes: MeetingMediaChange[]): void }>()

const { prefs, devices, error, bgBlurNotice, videoEnhanceEnabled, setVideoEnhance, effectivePrefs, loadPreferences, savePreferences, enumerateDevices } = useMediaSettings()
const { supported: faceSupported, enabled: faceEnabled, notice: faceNotice, loadSupport: loadFaceSupport, setEnabled: setFaceEnabled } = useFaceEnhancement()

const tab = ref('devices')
const cameraDevice = ref('__default__')
const micDevice = ref('__default__')
const speakerDevice = ref('__default__')
const micVolume = ref(80)
const bgBlur = ref(false)
const videoEnhance = ref(videoEnhanceEnabled.value)
const statusText = ref('')
const statusClass = ref('')
let statusTimer: number | null = null
let applyTimer: number | null = null
const pendingChanges = new Set<MeetingMediaChange>()
let saving = Promise.resolve()

function showStatus(text: string, kind: 'ok' | 'err' | 'info' = 'ok') {
  statusText.value = text
  statusClass.value = kind === 'err' ? 'is-err' : kind === 'info' ? 'is-info' : 'is-ok'
  if (statusTimer) window.clearTimeout(statusTimer)
  statusTimer = window.setTimeout(() => {
    statusText.value = ''
    statusClass.value = ''
  }, 2400)
}

async function syncFromPrefs() {
  tab.value = 'devices'
  statusText.value = ''
  statusClass.value = ''
  await loadPreferences()
  const p = effectivePrefs()
  cameraDevice.value = storedDevice(p?.cameraDeviceId)
  micDevice.value = storedDevice(p?.microphoneDeviceId)
  speakerDevice.value = storedDevice(p?.speakerDeviceId)
  micVolume.value = p?.micVolume ?? 80
  bgBlur.value = p?.vbMode === 'blur'
  videoEnhance.value = videoEnhanceEnabled.value
  await loadFaceSupport()
  faceEnabled.value = p?.faceEnhancement === 1 && faceSupported.value
  await enumerateDevices()
}

function labelOf(d: MediaDeviceInfo, fallback: string) {
  return d.label || `${fallback} ${d.deviceId.slice(0, 6)}`
}

function namedDevices(list: MediaDeviceInfo[]) {
  return list.filter((d) => d.deviceId && d.deviceId !== 'default')
}

function defaultDeviceName(list: MediaDeviceInfo[], fallback: string) {
  const marked = list.find((d) => d.deviceId === 'default' && d.label)
  const raw = marked?.label || list.find((d) => d.label && d.deviceId !== 'default')?.label || ''
  const name = raw.replace(/^(默认|Default|Communications)\s*[-–—:]\s*/i, '').trim()
  return name ? `默认 · ${name}` : `默认${fallback}`
}

function deviceIdOf(value: string) {
  return value === '__default__' ? '' : value
}

function storedDevice(id?: string) {
  return !id || id === 'default' ? '__default__' : id
}

function apply(change?: MeetingMediaChange) {
  if (change) pendingChanges.add(change)
  if (applyTimer) window.clearTimeout(applyTimer)
  applyTimer = window.setTimeout(() => {
    applyTimer = null
    const changes = [...pendingChanges]
    pendingChanges.clear()
    const values = {
      cameraDeviceId: deviceIdOf(cameraDevice.value),
      microphoneDeviceId: deviceIdOf(micDevice.value),
      speakerDeviceId: deviceIdOf(speakerDevice.value),
      micVolume: micVolume.value,
      vbMode: bgBlur.value ? 'blur' as const : 'off' as const,
    }
    saving = saving.then(() => doApply(changes, values))
  }, 180)
}

async function doApply(changes: MeetingMediaChange[], values: Pick<NonNullable<typeof prefs.value>,
  'cameraDeviceId' | 'microphoneDeviceId' | 'speakerDeviceId' | 'micVolume' | 'vbMode'>) {
  try {
    if (!prefs.value) await loadPreferences()
    if (!prefs.value) {
      showStatus('偏好加载失败，无法保存', 'err')
      return
    }
    await savePreferences({ ...prefs.value, ...values })
    if (changes.length) emit('changed', changes)
    showStatus('已应用')
  } catch {
    // 失败提示由 request.ts 拦截器统一弹后端 msg（第 7 项），这里不再叠第二条、也不自造文案
    showStatus('保存失败，请稍后重试', 'err')
  }
}

async function applyFace() {
  // 人脸增强只启停检测，不重建采集 —— 与设备类改动分开。
  try {
    await setFaceEnabled(faceEnabled.value)
    showStatus(faceEnabled.value ? '人脸增强已开启' : '人脸增强已关闭', 'info')
  } catch {
    showStatus('人脸增强切换失败', 'err')
  }
}

function applyEnhance() {
  setVideoEnhance(videoEnhance.value)
  emit('changed', ['video'])
  showStatus(videoEnhance.value ? '画质降噪已开启' : '画质降噪已关闭', 'info')
}
</script>

<style scoped>
.msp-note {
  font-size: 12px;
  color: var(--text-muted);
  line-height: 1.5;
}
.msp-status {
  margin: 0 0 10px;
  padding: 8px 10px;
  border-radius: 8px;
  font-size: 12px;
  line-height: 1.4;
}
.msp-status.is-ok {
  background: rgba(34, 197, 94, 0.12);
  color: var(--success-text, #15803d);
}
.msp-status.is-err {
  background: var(--danger-bg, rgba(239, 68, 68, 0.12));
  color: var(--danger-text, #b91c1c);
}
.msp-status.is-info {
  background: var(--primary-soft, rgba(22, 93, 255, 0.1));
  color: var(--primary-text, #165dff);
}
/* 项数变多后正文会顶出弹窗；el-dialog 是 teleport 到 body 的，:deep 打不到它，
   所以限高落在自己这层容器上 —— 不然就是"开关存在但看不见"。 */
.msp-body {
  max-height: 58vh;
  overflow-y: auto;
}
.msp-switch-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  column-gap: 16px;
}
.msp-switch-grid :deep(.el-form-item__label) {
  line-height: 1.35;
}
</style>
