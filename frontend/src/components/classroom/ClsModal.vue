<template>
  <Teleport to="body">
    <div class="modal-overlay" :class="{ show: modelValue }" @click.self="close">
      <div
        v-if="modelValue"
        class="schedule-modal cls-modal"
        :style="{ width: width }"
        role="dialog"
        aria-modal="true"
        :aria-label="title"
      >
        <div class="schedule-header">
          <div class="wt-dlg-head-left">
            <i class="wt-dlg-icon" :class="icon" />
            <h3>{{ title }}</h3>
          </div>
          <button type="button" class="modal-close" aria-label="关闭" @click="close">
            <i class="ri-close-line" />
          </button>
        </div>
        <div class="schedule-body cls-modal-body">
          <slot />
        </div>
        <div v-if="$slots.footer" class="modal-footer">
          <slot name="footer" />
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
withDefaults(defineProps<{ title: string; icon?: string; width?: string }>(), {
  icon: 'ri-graduation-cap-line',
  width: '600px',
})
const modelValue = defineModel<boolean>({ default: false })

function close() {
  modelValue.value = false
}
</script>
