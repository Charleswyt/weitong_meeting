<template>
  <div class="tz-cards" role="list">
    <article
      v-for="c in cities"
      :key="c.id"
      class="tz-card"
      role="listitem"
      :class="{
        'is-local': c.id === localId,
        'is-active': c.id === selectedId,
      }"
      @click="emit('select', c.id)"
    >
      <header class="tz-card-head">
        <div class="tz-card-titles">
          <strong class="tz-card-name">{{ c.name }}</strong>
          <span class="tz-card-zone">{{ c.timeZone }}</span>
        </div>
        <span v-if="prefs.showRelative" class="tz-card-rel">{{
          formatRelativeToLocal(date, c.timeZone)
        }}</span>
      </header>
      <div class="tz-card-time" aria-live="polite">
        {{ formatClockTime(date, c.timeZone, prefs) }}
      </div>
      <footer
        v-if="prefs.showDate || prefs.showOffset"
        class="tz-card-meta"
      >
        <span v-if="prefs.showDate">{{ formatClockDate(date, c.timeZone) }}</span>
        <span v-if="prefs.showDate && prefs.showOffset" class="tz-card-sep">·</span>
        <span v-if="prefs.showOffset">{{ formatUtcOffset(date, c.timeZone) }}</span>
      </footer>
    </article>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import {
  FEATURED_CITIES,
  LOCAL_CITY_ID,
  formatClockDate,
  formatClockTime,
  formatRelativeToLocal,
  formatUtcOffset,
  type TimeDisplayPrefs,
} from '@/utils/timeSettings'

const props = defineProps<{
  now: number
  prefs: TimeDisplayPrefs
  selectedId: string
}>()

const emit = defineEmits<{ select: [id: string] }>()

const cities = FEATURED_CITIES
const localId = LOCAL_CITY_ID
const date = computed(() => new Date(props.now))
</script>

<style scoped>
.tz-cards {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 8px;
}
.tz-card {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 8px 10px 7px;
  border-radius: 10px;
  background: var(--bg-card);
  border: 1px solid var(--border-color);
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.03);
  cursor: pointer;
  transition:
    border-color 0.15s,
    box-shadow 0.15s;
}
.tz-card:hover {
  border-color: color-mix(in srgb, var(--primary) 35%, var(--border-color));
}
.tz-card.is-local {
  border-color: color-mix(in srgb, var(--primary) 55%, var(--border-color));
  background: linear-gradient(
    180deg,
    color-mix(in srgb, var(--primary-soft) 70%, var(--bg-card)) 0%,
    var(--bg-card) 100%
  );
}
.tz-card.is-active {
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--primary) 28%, transparent);
}
.tz-card-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
}
.tz-card-titles {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
}
.tz-card-name {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--text-primary);
}
.tz-card-zone {
  font-size: 10.5px;
  color: var(--text-muted);
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}
.tz-card-rel {
  flex-shrink: 0;
  max-width: 46%;
  text-align: right;
  font-size: 10.5px;
  line-height: 1.3;
  color: var(--primary-text, var(--primary));
  font-weight: 500;
}
.tz-card-time {
  font-size: 18px;
  font-weight: 600;
  letter-spacing: 0.02em;
  font-variant-numeric: tabular-nums;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  color: var(--text-primary);
  line-height: 1.15;
}
.tz-card-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
  font-size: 11px;
  color: var(--text-muted);
  line-height: 1.3;
}
.tz-card-sep {
  opacity: 0.7;
}
@media (max-width: 1100px) {
  .tz-cards {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}
@media (max-width: 640px) {
  .tz-cards {
    grid-template-columns: 1fr;
  }
  .tz-card-time {
    font-size: 16px;
  }
}
</style>
