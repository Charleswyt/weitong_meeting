<template>
  <section class="settings-section">
    <h3 class="section-title">
      <i class="section-title-icon ri-question-line" />帮助与反馈
    </h3>

    <div class="setting-row">
      <div class="setting-left">
        <span class="setting-label">操作指引</span>
        <span class="setting-desc">按当前页面上真实有的操作来写</span>
      </div>
      <div class="setting-right">
        <button type="button" class="btn-ghost" @click="guideOpen = !guideOpen">
          {{ guideOpen ? "收起" : "查看" }}
        </button>
      </div>
    </div>
    <ol v-if="guideOpen" class="help-list">
      <li v-for="step in guide" :key="step.title">
        <b>{{ step.title }}</b>
        <p>{{ step.body }}</p>
      </li>
    </ol>

    <div class="setting-row">
      <div class="setting-left">
        <span class="setting-label">常见问题</span>
        <span class="setting-desc">只回答现在系统里实际会发生的情况</span>
      </div>
      <div class="setting-right">
        <button type="button" class="btn-ghost" @click="faqOpen = !faqOpen">
          {{ faqOpen ? "收起" : "查看" }}
        </button>
      </div>
    </div>
    <div v-if="faqOpen" class="help-faq">
      <details v-for="item in faq" :key="item.q">
        <summary>{{ item.q }}</summary>
        <p>{{ item.a }}</p>
      </details>
    </div>

    <div class="setting-row">
      <div class="setting-left">
        <span class="setting-label">意见反馈</span>
        <span class="setting-desc">提交后记到当前会议服务，可在登录页「关于我们」里看到同一条赞</span>
      </div>
      <div class="setting-right">
        <button type="button" class="btn-ghost" :disabled="liked || liking" @click="onLike">
          <i :class="liked ? 'ri-thumb-up-fill' : 'ri-thumb-up-line'" />
          {{ liked ? `已赞 ${likeCount}` : "点个赞" }}
        </button>
        <button type="button" class="btn-ghost" @click="formOpen = !formOpen">
          {{ formOpen ? "收起" : "写反馈" }}
        </button>
      </div>
    </div>
    <form v-if="formOpen" class="help-form" @submit.prevent="onSubmit">
      <p>给下面几项打分即可，也可以只写文字。1 到 5 星，可点半星。</p>
      <label v-for="item in items" :key="item.id" class="help-score">
        <span>{{ item.label }}</span>
        <el-rate v-model="item.score" allow-half clearable />
      </label>
      <textarea v-model="content" maxlength="300" rows="4" placeholder="遇到的具体问题或建议，最多 300 字" />
      <div class="help-form-bar">
        <span>{{ content.length }}/300</span>
        <button type="submit" class="btn-ghost" :disabled="submitting">
          {{ submitting ? "提交中…" : "提交反馈" }}
        </button>
      </div>
    </form>
  </section>
</template>

<script setup lang="ts">
import { onMounted, ref } from "vue";
import { ElMessage } from "element-plus";
import { getFeedbackSummary, likeApp, submitFeedback } from "@/api/feedback";

const guideOpen = ref(false);
const faqOpen = ref(false);
const formOpen = ref(false);
const liked = ref(false);
const likeCount = ref(0);
const liking = ref(false);
const submitting = ref(false);
const content = ref("");

const guide = [
  {
    title: "开会和入会",
    body: "首页可以快速会议、语音对讲或预约会议。会议卡片上的「入会」进入该场，「邀请」会把会议号、时间和入会链接复制出来。也可以在顶部粘贴会议号加入。",
  },
  {
    title: "等候室",
    body: "预约会议时打开等候室。后来的人先停在等候页，主持人在成员列表顶部的等候室里逐个放行或拒绝。成员列表里的「等候入场」是受邀但还没加入的人，不是这间等候室。",
  },
  {
    title: "会中操作",
    body: "底部栏控制麦克风、摄像头和共享。更多里可以打开画面批注、激光笔、会议水印、转录与翻译。主持人在成员列表底部可以全员静音，在等候室里可以逐个放行或拒绝。批注、激光笔和水印、单呼半双工会同步给同场的其他人；云端会议服务还是旧版时，对方暂时看不到。",
  },
  {
    title: "通讯录",
    body: "通讯录默认列出全部好友，按姓名拼音 A–Z 排列。可以建分组，在好友详情里勾选后，用「分组会议」或「分组语音」一次邀请这一组。",
  },
  {
    title: "暂时离开",
    body: "开会时切到其他页面，顶部会留下返回条。离开会中页约 5 分钟后本端会话会被收回：前 4 分半横幅为绿色，最后 30 秒变红并倒计时，到点后自动消失。",
  },
];

const faq = [
  {
    q: "验证码发不出去怎么办？",
    a: "当前云端短信通道会拒绝发送。登录请改用邮箱验证码。",
  },
  {
    q: "为什么附件、举手或表情别人看不到？",
    a: "聊天附件和语音、举手、表情回应已经写在本系统里。当前正在使用的会议服务如果还没有这些接口，发送时会提示接口不存在，或者只有自己这边先变化。会议服务更新后，其他人才能一起看到。",
  },
  {
    q: "转录为什么不是逐字出来，还偶尔冒出「是的」？",
    a: "识别按一小段话返回，不是逐字同传。只有「嗯」「是的」「对」这类附和、没有别的内容时，会被直接丢掉。",
  },
  {
    q: "点返回会议为什么进不去？",
    a: "离开会中画面约 5 分钟后，本端会话已经不在那场会里。横幅会在到点后消失，避免再点进一个已经无效的会议室。需要的话用会议号重新入会。",
  },
  {
    q: "等候室怎么放行？",
    a: "打开预约里的等候室后，非主持人先停在等候页。主持人在成员列表顶部可以看到等候名单，点「放行」或「拒绝」。被拒绝后需要主持人再次放行才能入会。",
  },
  {
    q: "会议水印为什么别人看不到？",
    a: "保存后会发给同场的其他人，布局仍是右下角、中央、平铺或斜向重复。云端会议服务还是旧版时，对方暂时看不到。",
  },
  {
    q: "好友详情里的会议次数为什么是横杠？",
    a: "次数按两个人参加过同一场会来累计，当时还不是好友也会记。当前会议服务还没有返回这项时，页面显示「—」，服务更新后会变成真实数字。",
  },
];

const items = ref([
  { id: "login", label: "登录是否顺畅", score: 0 },
  { id: "av", label: "音视频清晰度", score: 0 },
  { id: "stable", label: "会议稳定性", score: 0 },
  { id: "ui", label: "界面易用性", score: 0 },
  { id: "overall", label: "整体满意度", score: 0 },
]);

onMounted(async () => {
  try {
    const res = await getFeedbackSummary();
    if (res.data) {
      liked.value = res.data.liked;
      likeCount.value = res.data.likeCount;
    }
  } catch {
    /* 摘要接口不可用时仍允许提交文字反馈 */
  }
});

async function onLike() {
  if (liked.value || liking.value) return;
  liking.value = true;
  try {
    const res = await likeApp();
    if (res.data) {
      liked.value = res.data.liked;
      likeCount.value = res.data.likeCount;
    }
    ElMessage.success("感谢点赞");
  } catch {
    /* 拦截器已提示 */
  } finally {
    liking.value = false;
  }
}

async function onSubmit() {
  const text = content.value.trim().slice(0, 300);
  const rated = items.value.filter((item) => item.score > 0);
  if (!rated.length && !text) {
    ElMessage.warning("请至少给一项打分，或写一段意见");
    return;
  }
  if (submitting.value) return;
  submitting.value = true;
  try {
    await submitFeedback(
      items.value.map((item) => ({ id: item.id, label: item.label, score: item.score })),
      text,
    );
    content.value = "";
    items.value.forEach((item) => {
      item.score = 0;
    });
    formOpen.value = false;
    ElMessage.success("已收到您的反馈，谢谢");
  } catch {
    /* 拦截器已提示 */
  } finally {
    submitting.value = false;
  }
}
</script>

<style scoped>
.section-title {
  margin: 0 0 8px;
  font-size: 16px;
  font-weight: 700;
  color: var(--text-primary);
  display: inline-flex;
  align-items: center;
  gap: 8px;
}
.section-title-icon {
  width: 26px;
  height: 26px;
  border-radius: 8px;
  background: var(--primary-soft);
  color: var(--primary-text);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 14px;
}
.setting-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  padding: 14px 0;
}
.setting-left { display: flex; flex-direction: column; gap: 4px; flex: 1; min-width: 0; }
.setting-label { font-size: 14px; color: var(--text-primary); font-weight: 600; }
.setting-desc { font-size: 12px; color: var(--text-muted); }
.btn-ghost {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 8px 16px;
  background: var(--bg-hover);
  border: 1px solid var(--border-color);
  border-radius: 10px;
  color: var(--text-primary);
  font-size: 13px;
  cursor: pointer;
}
.btn-ghost:disabled { opacity: 0.6; cursor: default; }
.help-list,
.help-faq,
.help-form {
  margin: 0 0 8px;
  padding: 4px 0 8px;
}
.help-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding-left: 18px;
}
.help-list b {
  font-size: 13px;
  color: var(--text-primary);
}
.help-list p,
.help-faq p,
.help-form p {
  margin: 4px 0 0;
  font-size: 13px;
  line-height: 1.6;
  color: var(--text-secondary);
}
.help-faq details {
  border-top: 1px solid var(--border-soft);
  padding: 8px 0;
}
.help-faq summary {
  cursor: pointer;
  font-size: 13px;
  color: var(--text-primary);
}
.help-score {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-top: 8px;
  font-size: 13px;
  color: var(--text-primary);
}
.help-form textarea {
  width: 100%;
  margin-top: 10px;
  padding: 8px 10px;
  border-radius: 8px;
  border: 1px solid var(--border-color);
  background: var(--bg-input);
  color: var(--text-primary);
  font: inherit;
  resize: vertical;
}
.help-form-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 8px;
  font-size: 12px;
  color: var(--text-muted);
}
.setting-right {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}
</style>
