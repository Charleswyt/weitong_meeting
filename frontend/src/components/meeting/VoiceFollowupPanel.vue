<template>
  <Teleport to="body">
    <div class="vf" :class="{ open }">
      <button type="button" class="vf-chip" :class="{ live: transcribing }" :aria-expanded="open" @click="open = !open">
        <i class="ri-task-line" />
        <span>决议与待办</span>
        <em v-if="fu.visible.value.length">{{ fu.visible.value.length }}</em>
        <i v-if="transcribing" class="vf-dot" aria-hidden="true" />
      </button>

      <section v-if="open" class="vf-card" aria-label="决议与待办">
        <header class="vf-head">
          <div class="vf-title">
            <strong>决议与待办</strong>
            <small>
              决议 {{ fu.resolutionCount.value }} · 待办 {{ fu.todoCount.value }}
              <template v-if="fu.pending.value.length"> · {{ fu.pending.value.length }} 项待确认</template>
            </small>
          </div>
          <button type="button" class="vf-x" aria-label="收起" @click="open = false"><i class="ri-close-line" /></button>
        </header>

        <div class="vf-src">
          <span v-if="transcribing" class="vf-src-ok"><i class="ri-record-circle-line" />正在听，说到决定或安排时会自动记下</span>
          <template v-else>
            <span>需要先开启语音转写，才能从对话里识别。</span>
            <button type="button" class="vf-btn" @click="$emit('toggle-speech')"><i class="ri-translate-2" />开启语音转写</button>
          </template>
        </div>

        <!-- 条目 -->
        <ul v-if="fu.visible.value.length" class="vf-list">
          <li
            v-for="r in fu.visible.value"
            :key="r.id"
            class="vf-item"
            :class="[r.kind, { saved: r.status === 'saved', done: r.done }]"
          >
            <div class="vf-item-top">
              <span class="vf-kind" :class="r.kind">{{ r.kind === 'resolution' ? '决议' : '待办' }}</span>
              <span v-if="r.status === 'saved'" class="vf-tag ok"><i class="ri-check-line" />已记录</span>
              <button type="button" class="vf-ghost" title="忽略这条" aria-label="忽略" @click="fu.dismiss(r.id)">
                <i class="ri-close-line" />
              </button>
            </div>

            <p class="vf-matter" :title="r.source" @dblclick="startEdit(r.id, 'matter', r.matter)">
              <template v-if="editing?.id === r.id && editing.field === 'matter'">
                <input v-model="editText" class="vf-input" maxlength="200" @keydown.enter="commit" @keydown.esc="editing = null" @blur="commit" />
              </template>
              <template v-else>{{ r.matter }}</template>
            </p>

            <div class="vf-meta">
              <label>
                <i class="ri-user-line" />责任人
                <input
                  v-if="editing?.id === r.id && editing.field === 'owner'"
                  ref="inputRef"
                  v-model="editText"
                  class="vf-input"
                  maxlength="40"
                  @keydown.enter="commit"
                  @keydown.esc="editing = null"
                  @blur="commit"
                />
                <button
                  v-else
                  type="button"
                  class="vf-val"
                  :class="{ unset: r.owner === UNSET }"
                  :title="ownerHint(r.ownerFrom)"
                  @click="startEdit(r.id, 'owner', r.owner === UNSET ? '' : r.owner)"
                >
                  {{ r.owner }}<i class="ri-edit-2-line" />
                </button>
              </label>
              <label>
                <i class="ri-time-line" />时限
                <input
                  v-if="editing?.id === r.id && editing.field === 'due'"
                  ref="inputRef"
                  v-model="editText"
                  class="vf-input"
                  maxlength="64"
                  @keydown.enter="commit"
                  @keydown.esc="editing = null"
                  @blur="commit"
                />
                <button
                  v-else
                  type="button"
                  class="vf-val"
                  :class="{ unset: r.due === UNSET }"
                  @click="startEdit(r.id, 'due', r.due === UNSET ? '' : r.due)"
                >
                  {{ r.due }}<i class="ri-edit-2-line" />
                </button>
              </label>
            </div>

            <p class="vf-source"><b>{{ r.speaker || '—' }}</b> 说：{{ r.source }}</p>

            <div class="vf-act">
              <template v-if="r.status === 'saved'">
                <label class="vf-check"><input type="checkbox" :checked="r.done" @change="fu.toggleDone(r.id)" />已跟进</label>
              </template>
              <button v-else type="button" class="vf-btn primary" :disabled="fu.busy.value" @click="fu.confirm([r.id])">
                <i class="ri-check-line" />确认记录
              </button>
            </div>
          </li>
        </ul>
        <div v-else class="vf-empty">
          <i class="ri-chat-check-line" />
          <p>还没有识别到决议或待办</p>
          <small>比如：「会议决定本周内启用备用链路」「请王强周五前把配置更新一下」</small>
        </div>

        <footer v-if="fu.visible.value.length" class="vf-foot">
          <button type="button" class="vf-btn" @click="fu.copyAll()"><i class="ri-file-copy-line" />复制全部</button>
          <button
            type="button"
            class="vf-btn primary"
            :disabled="!fu.pending.value.length || fu.busy.value"
            @click="fu.confirmAll()"
          >
            <i class="ri-check-double-line" />全部确认{{ fu.pending.value.length ? `（${fu.pending.value.length}）` : '' }}
          </button>
        </footer>
      </section>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { nextTick, ref } from 'vue'
import { useVoiceFollowups, type SpokenLine } from '@/composables/useVoiceFollowups'
import { UNSET, type LiveFollowup } from '@/utils/liveFollowups'

const props = defineProps<{
  meetingId: number
  captions: SpokenLine[]
  transcribing: boolean
  selfName: string
  peerNames: string[]
}>()
defineEmits<{ (e: 'toggle-speech'): void }>()

const open = ref(false)
const fu = useVoiceFollowups({
  meetingId: () => props.meetingId,
  captions: () => props.captions,
  selfName: () => props.selfName,
  peerNames: () => props.peerNames,
})

type EditField = 'owner' | 'due' | 'matter'
const editing = ref<{ id: string; field: EditField } | null>(null)
const editText = ref('')
const inputRef = ref<HTMLInputElement | HTMLInputElement[] | null>(null)

function startEdit(id: string, field: EditField, value: string) {
  editing.value = { id, field }
  editText.value = value
  void nextTick(() => {
    const el = Array.isArray(inputRef.value) ? inputRef.value[0] : inputRef.value
    el?.focus()
    el?.select()
  })
}

function commit() {
  const e = editing.value
  if (!e) return
  editing.value = null
  void fu.edit(e.id, e.field, editText.value)
}

function ownerHint(from: LiveFollowup['ownerFrom']) {
  switch (from) {
    case 'named':
      return '原话点了名'
    case 'speaker':
      return '说话人自己说了「我来」'
    case 'accepted':
      return '对方回了「我来」'
    case 'addressee':
      return '根据「你」判断是对方'
    default:
      return '没识别到责任人，点一下可以补'
  }
}
</script>

<style scoped>
.vf { position: fixed; top: 64px; right: 16px; z-index: 940; display: flex; flex-direction: column; align-items: flex-end; gap: 8px; pointer-events: none; }
.vf > * { pointer-events: auto; }
.vf-chip {
  position: relative; display: inline-flex; align-items: center; gap: 6px; height: 34px; padding: 0 14px; border-radius: 999px; cursor: pointer;
  font-size: 13px; font-weight: 600; color: #e8eefc; border: 1px solid rgba(166, 190, 255, .28);
  background: rgba(22, 32, 54, .88); backdrop-filter: blur(10px); box-shadow: 0 6px 20px rgba(2, 8, 23, .35);
}
.vf-chip:hover, .vf.open .vf-chip { border-color: rgba(122, 162, 255, .7); }
.vf-chip em {
  min-width: 18px; height: 18px; padding: 0 5px; border-radius: 999px; font-style: normal; font-size: 11px; line-height: 18px;
  text-align: center; background: #165dff; color: #fff;
}
.vf-dot { position: absolute; top: 6px; right: 8px; width: 7px; height: 7px; border-radius: 50%; background: #34d399; animation: vf-pulse 1.4s infinite; }
.vf-chip.live .vf-dot { right: 6px; }
@keyframes vf-pulse { 0%, 100% { opacity: 1; } 50% { opacity: .25; } }

.vf-card {
  width: 360px; max-width: calc(100vw - 24px); max-height: min(640px, calc(100vh - 170px)); overflow-y: auto; display: flex; flex-direction: column; gap: 10px;
  padding: 14px; border-radius: 16px; color: #e8eefc; border: 1px solid rgba(166, 190, 255, .18);
  background: linear-gradient(180deg, rgba(28, 40, 64, .97), rgba(15, 23, 42, .97)); box-shadow: 0 18px 48px rgba(2, 8, 23, .5);
}
.vf-head { display: flex; align-items: flex-start; justify-content: space-between; gap: 8px; }
.vf-title strong { display: block; font-size: 15px; }
.vf-title small { font-size: 12px; color: #9fb0d4; }
.vf-x { width: 28px; height: 28px; border: none; border-radius: 8px; background: transparent; color: #9fb0d4; font-size: 18px; cursor: pointer; }
.vf-x:hover { background: rgba(255, 255, 255, .08); color: #fff; }


.vf-src { display: flex; flex-direction: column; gap: 8px; font-size: 12px; color: #b8c6e6; line-height: 1.55; }
.vf-src-ok { display: inline-flex; align-items: center; gap: 6px; color: #34d399; }

.vf-btn {
  display: inline-flex; align-items: center; justify-content: center; gap: 5px; height: 30px; padding: 0 12px; border-radius: 8px; cursor: pointer;
  font-size: 12px; font-weight: 600; color: #e8eefc; border: 1px solid rgba(166, 190, 255, .3); background: rgba(255, 255, 255, .06);
}
.vf-btn:hover:not(:disabled) { border-color: rgba(122, 162, 255, .8); }
.vf-btn.primary { background: #165dff; border-color: #165dff; color: #fff; }
.vf-btn:disabled { opacity: .45; cursor: not-allowed; }

.vf-list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 10px; }
.vf-item { padding: 10px 12px; border-radius: 12px; border: 1px solid rgba(166, 190, 255, .16); background: rgba(255, 255, 255, .04); border-left-width: 3px; }
.vf-item.resolution { border-left-color: #7aa2ff; }
.vf-item.todo { border-left-color: #fbbf24; }
.vf-item.saved { background: rgba(52, 211, 153, .07); }
.vf-item.done .vf-matter { text-decoration: line-through; opacity: .6; }
.vf-item-top { display: flex; align-items: center; gap: 6px; }
.vf-kind { padding: 1px 8px; border-radius: 999px; font-size: 11px; font-weight: 700; }
.vf-kind.resolution { background: rgba(122, 162, 255, .2); color: #9db8ff; }
.vf-kind.todo { background: rgba(251, 191, 36, .18); color: #fbbf24; }
.vf-tag { padding: 1px 7px; border-radius: 999px; font-size: 11px; background: rgba(255, 255, 255, .1); color: #b8c6e6; }
.vf-tag.ok { background: rgba(52, 211, 153, .18); color: #34d399; }
.vf-ghost { margin-left: auto; width: 24px; height: 24px; border: none; border-radius: 6px; background: transparent; color: #8294ba; cursor: pointer; }
.vf-ghost:hover { background: rgba(255, 255, 255, .1); color: #fff; }
.vf-matter { margin: 8px 0 6px; font-size: 14px; line-height: 1.55; font-weight: 600; word-break: break-word; }
.vf-meta { display: flex; flex-direction: column; gap: 4px; font-size: 12px; color: #9fb0d4; }
.vf-meta label { display: flex; align-items: center; gap: 5px; }
.vf-meta label i:first-child { color: #7aa2ff; }
.vf-val {
  display: inline-flex; align-items: center; gap: 4px; padding: 1px 6px; border: 1px dashed transparent; border-radius: 6px; background: transparent;
  color: #e8eefc; font-size: 12px; font-weight: 600; cursor: pointer;
}
.vf-val:hover { border-color: rgba(166, 190, 255, .5); }
.vf-val i { font-size: 12px; opacity: 0; color: #9fb0d4; }
.vf-val:hover i { opacity: 1; }
.vf-val.unset { color: #8294ba; font-weight: 500; }
.vf-input {
  flex: 1; min-width: 0; height: 26px; padding: 0 8px; border-radius: 6px; border: 1px solid #165dff; outline: none; font-size: 13px;
  background: rgba(15, 23, 42, .9); color: #e8eefc;
}
.vf-matter .vf-input { width: 100%; }
.vf-source { margin: 6px 0 0; font-size: 11px; line-height: 1.5; color: #7f90b5; word-break: break-word; }
.vf-source b { color: #9fb0d4; font-weight: 600; }
.vf-act { margin-top: 8px; display: flex; justify-content: flex-end; }
.vf-check { display: inline-flex; align-items: center; gap: 6px; font-size: 12px; color: #b8c6e6; cursor: pointer; }
.vf-empty { display: flex; flex-direction: column; align-items: center; gap: 4px; padding: 18px 8px; text-align: center; color: #8294ba; }
.vf-empty i { font-size: 30px; opacity: .6; }
.vf-empty p { margin: 0; font-size: 13px; }
.vf-empty small { font-size: 11px; line-height: 1.6; }
.vf-foot { display: flex; justify-content: space-between; gap: 8px; padding-top: 4px; }

@media (max-width: 760px) {
  .vf { top: 52px; right: 8px; left: 8px; align-items: stretch; }
  .vf-chip { align-self: flex-end; }
  .vf-card { width: auto; max-height: calc(100vh - 200px); }
}
</style>
