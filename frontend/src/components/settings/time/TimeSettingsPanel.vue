<template>
  <div class="tz-panel">
    <section class="tz-block">
      <div class="tz-block-head">
        <h3 class="section-title">
          <i class="section-title-icon ri-building-line" />常用城市
        </h3>
        <span class="tz-block-sub">北京为本地时间</span>
      </div>
      <CityTimeCards
        :now="now"
        :prefs="state.prefs"
        :selected-id="state.selectedId"
        @select="selectCity"
      />
    </section>

    <section class="tz-block">
      <div class="tz-block-head">
        <h3 class="section-title">
          <i class="section-title-icon ri-map-pin-add-line" />自定义城市
        </h3>
      </div>
      <CustomCityList
        :cities="orderedCustom"
        :now="now"
        :prefs="state.prefs"
        @add="addCity"
        @remove="removeCity"
        @rename="renameCity"
        @pin="pinCity"
        @move="moveCity"
        @reorder="reorderCity"
        @reset="resetCities"
      />
    </section>

    <section class="tz-block tz-block--last">
      <div class="tz-block-head">
        <h3 class="section-title">
          <i class="section-title-icon ri-slider-3-line" />显示偏好
        </h3>
      </div>
      <TimeDisplayPrefs :prefs="state.prefs" @update="updatePref" />
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import CityTimeCards from './CityTimeCards.vue'
import CustomCityList from './CustomCityList.vue'
import TimeDisplayPrefs from './TimeDisplayPrefs.vue'
import {
  FEATURED_CITIES,
  loadTimeSettings,
  saveTimeSettings,
  type TimeCity,
  type TimeDisplayPrefs as Prefs,
  type TimeSettingsState,
} from '@/utils/timeSettings'

const state = reactive<TimeSettingsState>(loadTimeSettings())
const now = ref(Date.now())
let timer = 0

const orderedCustom = computed(() => {
  const pinned = state.customCities.filter((c) => c.pinned)
  const rest = state.customCities.filter((c) => !c.pinned)
  return [...pinned, ...rest]
})

function persist() {
  saveTimeSettings({
    customCities: state.customCities.map((c) => ({ ...c })),
    prefs: { ...state.prefs },
    selectedId: state.selectedId,
  })
}

watch(state, persist, { deep: true })

function selectCity(id: string) {
  state.selectedId = id
}

function addCity(city: TimeCity) {
  if (state.customCities.some((c) => c.timeZone === city.timeZone)) return
  if (FEATURED_CITIES.some((c) => c.timeZone === city.timeZone)) {
    // 常用四城已在卡片区，自定义列表不再重复
    return
  }
  state.customCities.push({ ...city, pinned: false })
}

function removeCity(id: string) {
  state.customCities = state.customCities.filter((c) => c.id !== id)
  if (state.selectedId === id) state.selectedId = 'beijing'
}

function renameCity(id: string, name: string) {
  const row = state.customCities.find((c) => c.id === id)
  if (row) row.name = name
}

function pinCity(id: string) {
  const row = state.customCities.find((c) => c.id === id)
  if (row) row.pinned = !row.pinned
}

function moveCity(id: string, delta: number) {
  const list = orderedCustom.value
  const i = list.findIndex((c) => c.id === id)
  const j = i + delta
  if (i < 0 || j < 0 || j >= list.length) return
  const next = list.slice()
  const [item] = next.splice(i, 1)
  next.splice(j, 0, item)
  // 保留置顶分组：重排后写回，置顶标记不变
  state.customCities = next
}

function reorderCity(from: number, to: number) {
  const list = orderedCustom.value.slice()
  if (from < 0 || to < 0 || from >= list.length || to >= list.length) return
  const [item] = list.splice(from, 1)
  list.splice(to, 0, item)
  state.customCities = list
}

function resetCities() {
  state.customCities = []
  state.selectedId = 'beijing'
}

function updatePref(key: keyof Prefs, value: boolean) {
  state.prefs[key] = value
}

onMounted(() => {
  now.value = Date.now()
  timer = window.setInterval(() => {
    now.value = Date.now()
  }, 1000)
})

onBeforeUnmount(() => {
  window.clearInterval(timer)
})
</script>

<style scoped>
.tz-panel {
  display: flex;
  flex-direction: column;
  gap: 0;
  padding-bottom: 8px;
}
.tz-block {
  padding: 10px 0 14px;
  border-bottom: 1px solid var(--border-color);
}
.tz-block--last {
  border-bottom: 0;
}
.tz-block-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 8px;
}
.section-title {
  margin: 0;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 15px;
  font-weight: 600;
  color: var(--text-primary);
}
.section-title-icon {
  font-size: 16px;
  color: var(--primary-text, var(--primary));
}
.tz-block-sub {
  font-size: 12.5px;
  color: var(--text-muted);
}
</style>
