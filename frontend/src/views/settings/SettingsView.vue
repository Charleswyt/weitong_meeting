<template>
  <div
    class="settings-page"
    :class="{ 'has-video-preview': activeTab === 'meeting' && previewOpen }"
  >
    <div class="page-head">
      <div class="page-head-row">
        <h2>设置</h2>
        <nav class="settings-tabs" role="tablist" aria-label="设置分区">
          <button
            type="button"
            role="tab"
            class="settings-tab"
            :class="{ active: activeTab === 'meeting' }"
            :aria-selected="activeTab === 'meeting'"
            @click="activeTab = 'meeting'"
          >
            <i class="ri-vidicon-line" />
            <span>会议功能</span>
          </button>
          <button
            type="button"
            role="tab"
            class="settings-tab"
            :class="{ active: activeTab === 'assist' }"
            :aria-selected="activeTab === 'assist'"
            @click="activeTab = 'assist'"
          >
            <i class="ri-sparkling-2-line" />
            <span>辅助功能</span>
          </button>
          <button
            type="button"
            role="tab"
            class="settings-tab"
            :class="{ active: activeTab === 'time' }"
            :aria-selected="activeTab === 'time'"
            @click="activeTab = 'time'"
          >
            <i class="ri-time-line" />
            <span>时间设置</span>
          </button>
          <button
            type="button"
            role="tab"
            class="settings-tab"
            :class="{ active: activeTab === 'system' }"
            :aria-selected="activeTab === 'system'"
            @click="activeTab = 'system'"
          >
            <i class="ri-user-settings-line" />
            <span>账号与系统</span>
          </button>
        </nav>
      </div>
    </div>

    <div class="settings-body">
      <!-- ═══ Tab 1: 会议功能（视频 / 音频 / 传输） ═══ -->
      <template v-if="activeTab === 'meeting'">
        <section class="settings-section">
          <div class="section-head">
            <h3 class="section-title">
              <i class="section-title-icon ri-vidicon-line" />视频
            </h3>
            <button
              type="button"
              class="preview-toggle-btn"
              :class="{ active: previewOpen, 'in-use': meetingStore.inMeeting }"
              :disabled="previewStarting || meetingStore.inMeeting"
              :title="
                meetingStore.inMeeting ? '当前正在会议中，摄像头使用中' : ''
              "
              @click="togglePreview"
            >
              <i
                :class="
                  meetingStore.inMeeting
                    ? 'ri-vidicon-line'
                    : previewStarting
                      ? 'ri-loader-4-line spin'
                      : previewOpen
                        ? 'ri-eye-off-line'
                        : 'ri-camera-lens-line'
                "
              />
              <span>{{
                meetingStore.inMeeting
                  ? "使用中"
                  : previewStarting
                    ? "正在打开…"
                    : previewOpen
                      ? "关闭画面预览"
                      : "预览画面"
              }}</span>
            </button>
          </div>

          <div class="video-layout" :class="{ 'with-preview': previewOpen }">
            <div class="video-controls">
              <div class="setting-row">
                <div class="setting-left">
                  <span class="setting-label">摄像头</span>
                  <span class="setting-desc">选择入会时使用的摄像头设备</span>
                </div>
                <div class="setting-right">
                  <select v-model="form.cameraDeviceId" class="setting-select">
                    <option value="">默认摄像头</option>
                    <option
                      v-for="d in devices.cameras"
                      :key="d.deviceId"
                      :value="d.deviceId"
                    >
                      {{ d.label || "摄像头 " + d.deviceId.slice(0, 8) }}
                    </option>
                  </select>
                </div>
              </div>

              <div class="setting-row">
                <div class="setting-left">
                  <span class="setting-label">视频分辨率</span>
                  <span class="setting-desc"
                    >采集期望值，实际以设备能力为准；越高越清晰、占带宽也越多</span
                  >
                </div>
                <div class="setting-right">
                  <select v-model="form.videoResolution" class="setting-select">
                    <option value="480p">480P 流畅</option>
                    <option value="720p">720P 标清</option>
                    <option value="1080p">1080P 高清（推荐）</option>
                  </select>
                </div>
              </div>

              <div class="setting-row">
                <div class="setting-left">
                  <span class="setting-label">最大帧率</span>
                  <span class="setting-desc">按本机摄像头能力列出可选档位</span>
                </div>
                <div class="setting-right">
                  <select
                    v-model.number="form.videoMaxFps"
                    class="setting-select"
                  >
                    <option v-for="fps in fpsOptions" :key="fps" :value="fps">
                      {{ fps }} FPS
                    </option>
                  </select>
                </div>
              </div>

              <div class="setting-row">
                <div class="setting-left">
                  <span class="setting-label">浏览器视频发送上限</span>
                  <span class="setting-desc"
                    >摄像头和共享屏幕默认根据发送网络自动调整码率。重新开启视频后生效。</span
                  >
                </div>
                <div class="setting-right">
                  <select
                    v-model.number="form.videoTargetBitrateKbps"
                    class="setting-select"
                  >
                    <option :value="0">自适应（默认）</option>
                    <option :value="20">20 Kbps</option>
                    <option :value="40">40 Kbps</option>
                    <option :value="60">60 Kbps</option>
                    <option :value="80">80 Kbps</option>
                    <option :value="100">100 Kbps</option>
                    <option :value="150">150 Kbps</option>
                    <option :value="200">200 Kbps</option>
                    <option :value="300">300 Kbps</option>
                    <option :value="400">400 Kbps</option>
                    <option :value="500">500 Kbps</option>
                    <option :value="600">600 Kbps</option>
                    <option :value="700">700 Kbps</option>
                    <option :value="800">800 Kbps</option>
                    <option :value="900">900 Kbps</option>
                    <option :value="1000">1000 Kbps</option>
                  </select>
                </div>
              </div>

              <div class="setting-row">
                <div class="setting-left">
                  <span class="setting-label">画质降噪与弱光增强</span>
                  <span class="setting-desc"
                    >GPU 实时保边降噪并柔和提亮暗部，本端与观看方同时生效</span
                  >
                </div>
                <div class="setting-right">
                  <div
                    class="toggle-switch"
                    :class="{ on: videoEnhanceEnabled }"
                    @click="toggleVideoEnhance"
                  ></div>
                </div>
              </div>

              <div class="setting-row">
                <div class="setting-left">
                  <span class="setting-label">镜像我的视频</span>
                  <span class="setting-desc"
                    >本地预览画面左右翻转，观看方不受影响</span
                  >
                </div>
                <div class="setting-right">
                  <div
                    class="toggle-switch"
                    :class="{ on: form.mirrorVideo }"
                    @click="form.mirrorVideo = !form.mirrorVideo"
                  ></div>
                </div>
              </div>

              <div v-if="BG_BLUR_AVAILABLE" class="setting-row">
                <div class="setting-left">
                  <span class="setting-label">背景虚化</span>
                  <span class="setting-desc"
                    >自动识别人像并虚化背景，可在右侧预览实时查看效果</span
                  >
                </div>
                <div class="setting-right">
                  <div
                    class="toggle-switch"
                    :class="{ on: form.vbMode === 'blur' }"
                    @click="
                      form.vbMode = form.vbMode === 'blur' ? 'off' : 'blur'
                    "
                  ></div>
                </div>
              </div>

              <div class="setting-row">
                <div class="setting-left">
                  <span class="setting-label">人脸增强</span>
                  <span class="setting-desc">{{
                    faceSupported
                      ? "识别人脸区域并优先保障编码清晰度，开启预览可实时查看锁定区域"
                      : faceNotice
                  }}</span>
                </div>
                <div class="setting-right">
                  <div
                    class="toggle-switch"
                    :class="{ on: faceSupported && form.faceEnhancement === 1 }"
                    @click="toggleFace"
                  ></div>
                </div>
              </div>
            </div>

            <!-- 右侧实时画面预览面板（复用同一份摄像头流，不重复抢占设备） -->
            <aside v-if="previewOpen" class="video-preview-pane">
              <div class="vp-card">
                <div class="vp-head">
                  <span class="vp-title">
                    <i class="vp-live-dot" />
                    实时预览
                  </span>
                  <span v-if="previewMeta" class="vp-meta">{{
                    previewMeta
                  }}</span>
                </div>

                <div class="vp-stage">
                  <video
                    ref="previewVideoRef"
                    class="vp-video"
                    :class="{ 'is-mirror': form.mirrorVideo }"
                    autoplay
                    playsinline
                    muted
                  />

                  <!-- 人脸增强开启时：实时叠加人脸锁定框与轻度清晰高亮示意 -->
                  <div
                    v-if="facePreviewActive && previewFaceBoxes.length"
                    class="vp-face-layer"
                    aria-hidden="true"
                  >
                    <div
                      v-for="(box, idx) in previewFaceBoxes"
                      :key="idx"
                      class="vp-face-box"
                      :style="faceBoxStyle(box)"
                    >
                      <span class="vp-face-tag">人脸增强区域</span>
                    </div>
                  </div>

                  <div v-if="previewBusyText" class="vp-overlay-badge">
                    <i class="ri-loader-4-line spin" />
                    <span>{{ previewBusyText }}</span>
                  </div>

                  <div v-if="previewError" class="vp-error-mask">
                    <i class="ri-camera-off-line" />
                    <p>{{ previewError }}</p>
                    <button
                      type="button"
                      class="btn-ghost"
                      @click="startVideoPreview(true)"
                    >
                      重新尝试
                    </button>
                  </div>
                </div>

                <div class="vp-tags">
                  <span class="vp-chip" :class="{ on: videoEnhanceEnabled }">
                    <i class="ri-magic-line" /> 降噪增强
                    {{ videoEnhanceEnabled ? "开" : "关" }}
                  </span>
                  <span
                    v-if="BG_BLUR_AVAILABLE"
                    class="vp-chip"
                    :class="{ on: form.vbMode === 'blur' }"
                  >
                    <i class="ri-contrast-drop-2-line" /> 背景虚化
                    {{ form.vbMode === "blur" ? "开" : "关" }}
                  </span>
                  <span class="vp-chip" :class="{ on: facePreviewActive }">
                    <i class="ri-user-smile-line" /> 人脸增强
                    {{ facePreviewActive ? "开" : "关" }}
                  </span>
                </div>

                <p v-if="previewNotice" class="vp-notice">
                  {{ previewNotice }}
                </p>
                <p v-else class="vp-tip">
                  复用当前摄像头数据流，切换左侧降噪、虚化、镜像与人脸增强时可实时对比画面差异。
                </p>
              </div>
            </aside>
          </div>
        </section>

        <section class="settings-section">
          <h3 class="section-title">
            <i class="section-title-icon ri-volume-up-line" />音频
          </h3>

          <div class="setting-row">
            <div class="setting-left">
              <span class="setting-label">麦克风</span>
              <span class="setting-desc">选择入会时使用的麦克风设备</span>
            </div>
            <div class="setting-right audio-test-right">
              <div class="audio-test-row">
                <select
                  v-model="form.microphoneDeviceId"
                  class="setting-select"
                >
                  <option value="">默认麦克风（自动选本机有效口）</option>
                  <option
                    v-for="d in devices.microphones"
                    :key="d.deviceId"
                    :value="d.deviceId"
                  >
                    {{ d.label || "麦克风 " + d.deviceId.slice(0, 8) }}
                  </option>
                </select>
                <button
                  type="button"
                  class="audio-test-btn"
                  :class="{ active: micTesting }"
                  @click="toggleMicTest"
                >
                  <i
                    :class="micTesting ? 'ri-stop-circle-line' : 'ri-mic-line'"
                  />
                  <span>{{ micTesting ? "停止测试" : "输入测试" }}</span>
                </button>
              </div>
              <div
                v-if="micTesting"
                class="mic-meter"
                aria-label="麦克风输入音量"
              >
                <div class="mic-meter-track">
                  <div
                    class="mic-meter-fill"
                    :style="{ width: micLevelPct + '%' }"
                  />
                </div>
                <span class="mic-meter-val">{{ micLevelPct }}%</span>
              </div>
            </div>
          </div>

          <div class="setting-row">
            <div class="setting-left">
              <span class="setting-label">扬声器</span>
              <span class="setting-desc">选择播放会议声音的输出设备</span>
            </div>
            <div class="setting-right audio-test-right">
              <div class="audio-test-row">
                <select v-model="form.speakerDeviceId" class="setting-select">
                  <option value="">默认扬声器（自动选本机有效口）</option>
                  <option
                    v-for="d in devices.speakers"
                    :key="d.deviceId"
                    :value="d.deviceId"
                  >
                    {{ d.label || "扬声器 " + d.deviceId.slice(0, 8) }}
                  </option>
                </select>
                <button
                  type="button"
                  class="audio-test-btn"
                  :class="{ active: speakerTesting }"
                  @click="toggleSpeakerTest"
                >
                  <i
                    :class="
                      speakerTesting
                        ? 'ri-stop-circle-line'
                        : 'ri-volume-up-line'
                    "
                  />
                  <span>{{
                    speakerTesting
                      ? `停止测试 (${speakerTestRemain}s)`
                      : "音量测试"
                  }}</span>
                </button>
              </div>
            </div>
          </div>

          <div class="setting-row volume-pair-row">
            <div class="volume-pair-cell">
              <div class="setting-left">
                <span class="setting-label">麦克风音量</span>
                <span class="setting-desc">拖动滑块调整输入音量</span>
              </div>
              <div class="setting-right">
                <div class="volume-control">
                  <input
                    type="range"
                    v-model.number="form.micVolume"
                    min="0"
                    max="100"
                    class="volume-slider"
                  />
                  <span class="volume-value">{{ form.micVolume }}%</span>
                </div>
              </div>
            </div>

            <div class="volume-pair-cell">
              <div class="setting-left">
                <span class="setting-label">音频音量</span>
                <span class="setting-desc">拖动滑块调整输出音量</span>
              </div>
              <div class="setting-right">
                <div class="volume-control">
                  <input
                    type="range"
                    v-model.number="speakerVolume"
                    min="0"
                    max="100"
                    class="volume-slider"
                  />
                  <span class="volume-value">{{ speakerVolume }}%</span>
                </div>
              </div>
            </div>
          </div>

          <div class="setting-row">
            <div class="setting-left">
              <span class="setting-label">自动调节麦克风音量</span>
              <span class="setting-desc">根据环境噪声自动调整输入音量</span>
            </div>
            <div class="setting-right">
              <div
                class="toggle-switch"
                :class="{ on: form.autoGain }"
                @click="form.autoGain = !form.autoGain"
              ></div>
            </div>
          </div>

          <div class="setting-row">
            <div class="setting-left">
              <span class="setting-label">音频降噪</span>
              <span class="setting-desc">抑制键盘、风扇等背景噪声</span>
            </div>
            <div class="setting-right">
              <div
                class="toggle-switch"
                :class="{ on: form.noiseSuppression }"
                @click="form.noiseSuppression = !form.noiseSuppression"
              ></div>
            </div>
          </div>
        </section>

        <section class="settings-section">
          <h3 class="section-title">
            <i class="section-title-icon ri-broadcast-line" />传输
          </h3>
          <VideoDeliverySettings />
        </section>
      </template>

      <!-- ═══ Tab 2: 辅助功能（录制 / 转录翻译术语库） ═══ -->
      <template v-else-if="activeTab === 'assist'">
        <section class="settings-section">
          <h3 class="section-title">
            <i class="section-title-icon ri-record-circle-line" />录制
          </h3>

          <div class="setting-row">
            <div class="setting-left">
              <span class="setting-label">本地录制保存位置</span>
              <span class="setting-desc is-value">{{ saveDirDesc }}</span>
            </div>
            <div class="setting-right location-row">
              <span class="location-path" :class="{ unset: !pickedDirName }">{{
                saveDirText
              }}</span>
              <button
                v-if="dirBlocker === 'ok'"
                class="btn-ghost"
                @click="crossOriginFrame ? openDirPickerWindow() : changePath()"
              >
                {{ pickedDirName ? "更换位置" : "选择位置" }}
              </button>
              <button v-if="pickedDirName" class="btn-ghost" @click="resetPath">
                取消本机授权
              </button>
            </div>
          </div>

          <div class="setting-row">
            <div class="setting-left">
              <span class="setting-label">本地录制画质</span>
              <span class="setting-desc"
                >只改本机这份录制的码率与体积，不影响别人在会里看到的画面</span
              >
            </div>
            <div class="setting-right">
              <select v-model="form.recordingQuality" class="setting-select">
                <option value="high">高（约 30 MB/分钟·路）</option>
                <option value="medium">中（约 15 MB/分钟·路）</option>
                <option value="low">低（约 8 MB/分钟·路）</option>
              </select>
            </div>
          </div>

          <div class="setting-row">
            <div class="setting-left">
              <span class="setting-label">本地录制帧率</span>
              <span class="setting-desc"
                >每秒为每一路画几帧；源本身不足时不会补成重复帧</span
              >
            </div>
            <div class="setting-right">
              <select v-model.number="form.recordingFps" class="setting-select">
                <option :value="25">25 帧/秒</option>
                <option :value="30">30 帧/秒</option>
                <option :value="60">60 帧/秒</option>
                <option :value="120">120 帧/秒</option>
              </select>
            </div>
          </div>

          <div class="setting-row">
            <div class="setting-left">
              <span class="setting-label">
                入会时自动本地录制
                <span class="todo-tag">暂未接入</span>
              </span>
              <span class="setting-desc">仅录制者本人可查看本机录制</span>
            </div>
            <div class="setting-right">
              <div
                class="toggle-switch disabled"
                title="入会自动开录暂未实现，请在会中手动开录"
              ></div>
            </div>
          </div>

          <div class="setting-row">
            <div class="setting-left">
              <span class="setting-label">加密云录制</span>
              <span class="setting-desc"
                >由主持人在会中开启。成员同意后录制，回放由主持人分发。</span
              >
            </div>
          </div>
        </section>

        <section class="settings-section">
          <h3 class="section-title">
            <i class="section-title-icon ri-translate-2" />转录翻译术语库
          </h3>
          <GlossarySettings />
        </section>
      </template>

      <!-- ═══ Tab 3: 时间设置（世界时区 / 城市 / 偏好） ═══ -->
      <template v-else-if="activeTab === 'time'">
        <TimeSettingsPanel />
      </template>

      <!-- ═══ Tab 4: 账号与系统（账号信息 / 网络检测 / 关于） ═══ -->
      <template v-else>
        <!-- 账号信息：原型这两行是矢量图层，头像/登录名是我方已有能力 -->
        <section class="settings-section">
          <h3 class="section-title">
            <i class="section-title-icon ri-user-3-line" />账号信息
          </h3>
          <div class="setting-row">
            <div class="setting-left">
              <span class="setting-label">头像</span>
              <span class="setting-desc"
                >支持 PNG / JPEG / WebP，上传前自动裁成 256×256</span
              >
            </div>
            <div class="setting-right avatar-right">
              <span class="avatar-preview">
                <img
                  v-if="avatarSrc"
                  :src="avatarSrc"
                  alt="当前头像"
                  @error="onAvatarError"
                />
                <em v-else>{{ avatarChar }}</em>
              </span>
              <input
                ref="avatarInputRef"
                type="file"
                accept="image/png,image/jpeg,image/webp"
                hidden
                @change="onAvatarPicked"
              />
              <el-button size="small" :loading="avatarBusy" @click="pickAvatar">
                {{ avatarSrc ? "更换头像" : "上传头像" }}
              </el-button>
              <el-button
                v-if="avatarSrc"
                size="small"
                type="danger"
                plain
                :loading="avatarBusy"
                @click="removeAvatar"
              >
                移除
              </el-button>
            </div>
          </div>
          <div class="setting-row">
            <div class="setting-left">
              <span class="setting-label">登录账号</span>
              <span class="setting-desc is-value">{{
                userStore.userInfo?.username || "–"
              }}</span>
            </div>
            <div class="setting-right">
              <!-- 账号名不可改，改的是"别人看到的我"：显示名（失焦即存，空值不覆盖） -->
              <input
                v-model="displayName"
                class="setting-input"
                maxlength="32"
                placeholder="显示名"
                @change="onDisplayNameBlur"
              />
            </div>
          </div>
          <div class="setting-row">
            <div class="setting-left">
              <span class="setting-label">上次登录</span>
              <span class="setting-desc">时间、IP 地址与登录位置</span>
            </div>
            <div class="setting-right login-audit-right">
              <span class="audit-chip">
                <i class="ri-time-line" />
                <span>{{ loginAudit.time || "—" }}</span>
              </span>
              <span class="audit-chip">
                <i class="ri-global-line" />
                <span>{{ loginAudit.ip || "—" }}</span>
              </span>
              <span class="audit-chip is-loc">
                <i class="ri-map-pin-2-line" />
                <span>{{ loginAudit.location || "—" }}</span>
              </span>
            </div>
          </div>
        </section>

        <section class="settings-section">
          <h3 class="section-title">
            <i class="section-title-icon ri-wifi-line" />网络检测
          </h3>

          <div class="setting-row">
            <div class="setting-left">
              <span class="setting-label">网络质量检测</span>
              <span class="setting-desc"
                >测的是本机到云端会议平台的网络质量（时延与吞吐），用于评估入会链路；不是运营商通用宽带测速</span
              >
            </div>
            <div class="setting-right">
              <button
                class="btn-primary"
                :disabled="netBusy"
                @click="runNetTest"
              >
                {{
                  netBusy
                    ? `检测中 ${netElapsedText}`
                    : netResult
                      ? "重新检测"
                      : "开始检测"
                }}
              </button>
            </div>
          </div>

          <div v-if="!netResult && !netBusy" class="net-hint">
            <span class="net-hint-icon">ℹ️</span>
            <span>尚未检测，点击「开始检测」了解当前网络质量</span>
          </div>
          <div v-else-if="netError" class="net-hint warn">
            <span class="net-hint-icon ri-error-warning-line" />
            <span>{{ netError }}</span>
          </div>

          <template v-if="netResult">
            <div class="net-hint" :class="netResult.level">
              <span class="net-hint-icon" :class="netResultIcon" />
              <span>{{ netVerdict }}</span>
            </div>
            <div class="net-metrics">
              <div v-for="m in netMetrics" :key="m.label" class="net-metric">
                <span class="net-metric-label">{{ m.label }}</span>
                <span class="net-metric-value">{{ m.value }}</span>
              </div>
            </div>
            <p class="net-note">
              上接收测本机到当前系统的真实收发包；「会议链路延迟」是系统到会议平台的往返
            </p>
          </template>
        </section>

        <HelpFeedback />

        <!-- 关于：只放"我这是什么版本、每版改了什么"。 -->
        <section class="settings-section">
          <h3 class="section-title">
            <i class="section-title-icon ri-information-line" />关于
          </h3>
          <div class="setting-row">
            <div class="setting-left">
              <span class="setting-label">版本信息</span>
              <span class="setting-desc is-value">{{ versionDesc }}</span>
            </div>
            <div class="setting-right">
              <button class="btn-ghost" @click="versionDialogVisible = true">
                查看更新日志
              </button>
            </div>
          </div>
        </section>
      </template>
    </div>

    <VersionDialog v-model="versionDialogVisible" />
  </div>
</template>

<script setup lang="ts">
import GlossarySettings from "@/components/meeting/GlossarySettings.vue";
import VideoDeliverySettings from "@/components/VideoDeliverySettings.vue";
import { sitePath } from "@/utils/sitePath";
import {
  computed,
  nextTick,
  onBeforeUnmount,
  onMounted,
  reactive,
  ref,
  watch,
} from "vue";
import { ElMessage } from "element-plus";
import { ApiError, assetUrl } from "@/utils/request";
import {
  getSpeakerVolume,
  pickPreferredSpeakerId,
  setSpeakerVolume,
} from "@/utils/audioRouting";
import { useMediaSettings } from "@/composables/useMediaSettings";
import { useUserStore } from "@/store/user";
import { useMeetingStore } from "@/store/meeting";
import {
  DirPickerBlockedError,
  clearRecordingDir,
  dirPickerBlocker,
  getRecordingDirName,
  inCrossOriginFrame,
  pickRecordingDir,
  type DirPickerBlocker,
} from "@/utils/localRecorder";
import {
  measureNetwork,
  NET_TEST_DURATION_MS,
  type NetQuality,
} from "@/utils/mediaTest";
import { clearAvatar, updateDisplayName, uploadAvatar } from "@/api/user";
import { toAvatarBlob } from "@/utils/avatarImage";
import { DEFAULT_VIDEO_UPLINK_KBPS, type UserSettingsVo } from "@/api/settings";
import { BG_BLUR_AVAILABLE } from "@/utils/virtualBackground";
import { createBgBlurTrack, type BgBlurSession } from "@/utils/bgBlur";
import {
  createVideoEnhanceTrack,
  type VideoEnhanceSession,
} from "@/utils/videoEnhance";
import {
  createFaceRoiObserver,
  loadFaceDetector,
  type FaceRegion,
  type FaceRoiObserver,
} from "@/utils/faceRoi";
import { useFaceEnhancement } from "@/composables/useFaceEnhancement";
import VersionDialog from "@/components/dialogs/VersionDialog.vue";
import HelpFeedback from "@/components/settings/HelpFeedback.vue";
import TimeSettingsPanel from "@/components/settings/time/TimeSettingsPanel.vue";
import { currentRelease } from "@/data/changelog";
import { businessDayKey } from "@/utils/time";

type SettingsTab = "meeting" | "assist" | "system" | "time";
const activeTab = ref<SettingsTab>("meeting");

const {
  devices,
  videoEnhanceEnabled,
  setVideoEnhance,
  capturedCameraTrack,
  loadPreferences,
  savePreferences,
  enumerateDevices,
} = useMediaSettings();
const {
  supported: faceSupported,
  notice: faceNotice,
  loadSupport: loadFaceSupport,
} = useFaceEnhancement();

const userStore = useUserStore();
const meetingStore = useMeetingStore();
const avatarInputRef = ref<HTMLInputElement | null>(null);
const avatarBusy = ref(false);

// 「关于」区块：版本号取自数据模块第一条（唯一来源），发布日期同源。
// 构建时间由构建期注入，拿不到就是"开发态"—— 不显示空白，也不编一个日期。
// 注入的是 ISO UTC 串（+00:00），**必须过 formatDateTime 转业务时区**再显示：
// 直接摆 UTC 串给用户看，08:13 打的包会显示成 00:13，差 8 小时（录制文件名踩过同样的坑）。
const versionDialogVisible = ref(false);
const versionDesc = computed(() => {
  const rel = currentRelease();
  const released = businessDayKey(rel.date);
  return `${rel.version} · ${released}`;
});
// 后端删掉了旧文件，浏览器却还可能拿缓存里的同名资源，所以失败时不自动重试。
const avatarBroken = ref(false);

const avatarSrc = computed(() => {
  const a = userStore.userInfo?.avatar;
  return a && !avatarBroken.value ? assetUrl(a) : "";
});
const avatarChar = computed(() =>
  (userStore.userInfo?.displayName || "用").charAt(0),
);

import { resolveLoginAudit, type LoginAuditDisplay } from "@/utils/loginAudit";

const displayName = ref("");
const displayNameBusy = ref(false);
const loginAudit = computed<LoginAuditDisplay>(() =>
  resolveLoginAudit(userStore.userInfo as any),
);
watch(
  () => userStore.userInfo?.displayName,
  (v) => {
    displayName.value = v || "";
  },
  { immediate: true },
);

// 显示名同样"改完即存"，但要等失焦：一边打字一边请求会把半成品存进库
function onDisplayNameBlur() {
  const v = displayName.value.trim();
  if (!v || v === (userStore.userInfo?.displayName || "")) return;
  void saveDisplayName();
}

async function saveDisplayName() {
  displayNameBusy.value = true;
  try {
    const res = await updateDisplayName(displayName.value.trim());
    const saved = res.data!.displayName;
    if (userStore.userInfo) userStore.userInfo.displayName = saved;
    displayName.value = saved;
    ElMessage.success("显示名已更新");
  } catch {
    /* 后端 msg 由拦截器弹一次；这里把输入框收回真实值，别让页面显示一个没存上的名字 */
    displayName.value = userStore.userInfo?.displayName || "";
  } finally {
    displayNameBusy.value = false;
  }
}

function pickAvatar() {
  avatarInputRef.value?.click();
}

function onAvatarError() {
  avatarBroken.value = true;
  ElMessage.error("头像读取失败，请重新上传");
}

async function onAvatarPicked(e: Event) {
  const input = e.target as HTMLInputElement;
  const file = input.files?.[0];
  input.value = "";
  if (!file) return;
  avatarBusy.value = true;
  let blob: Blob;
  try {
    blob = await toAvatarBlob(file);
  } catch (err) {
    // 本地图片解码/画布缩放失败，不经过后端，拦截器弹不到 —— 原始报错只进控制台，弹窗不露技术细节
    console.warn("[settings] 头像本地读取失败", err);
    ElMessage.error("头像读取失败，请换一张图片或重新选择");
    avatarBusy.value = false;
    return;
  }
  try {
    await uploadAvatar(blob);
    await userStore.fetchUserInfo();
    avatarBroken.value = false;
    ElMessage.success("头像已更新");
  } catch {
    /* 后端 msg 由 request 拦截器统一弹一次，这里只复位状态 */
  } finally {
    avatarBusy.value = false;
  }
}

async function removeAvatar() {
  avatarBusy.value = true;
  try {
    await clearAvatar();
    await userStore.fetchUserInfo();
    ElMessage.success("头像已移除");
  } catch {
    /* 后端 msg 由 request 拦截器统一弹一次，这里只复位状态 */
  } finally {
    avatarBusy.value = false;
  }
}

// 第 30 项：页面上不再有"保存/重置"总开关，每一项改动各自防抖后落库。
// 第 35 条：反馈走一次性提示（与「显示名已更新」同一套），不在页头挂常驻状态条。
const AUTOSAVE_DEBOUNCE_MS = 500;
let saveTimer: number | null = null;
// 首次装载与失败回滚都在写 form，这两段不能被判成"用户改动"再存回去
let hydrating = true;
let lastSaved: UserSettingsVo | null = null;

// 第 31 项：显示实际写入路径。硬约束是网页只能读出用户所选文件夹的名字，读不到绝对路径，
// 所以路径显示到"所选文件夹"这一层，hxt 层级是我方自己建的，可以照实写全。
const HXT_PATH = "hxt/{登录账号}/{录制时刻}/{会议编号}";
const pickedDirName = ref<string | null>(null);
const dirBlocker = ref<DirPickerBlocker>("ok");
const crossOriginFrame = ref(false);

/** 事前能断定的两种"选不了"，各对应一句实话；被嵌着不算其中之一（见 dirPickerBlocker 的说明）。 */
const BLOCKER_COPY: Record<
  Exclude<DirPickerBlocker, "ok">,
  { text: string; desc: string; fix: string }
> = {
  unsupported: {
    text: "本机浏览器不支持直接写目录",
    desc: "此浏览器不能直接写目录，产物留在本地录制库",
    fix: "这台设备的浏览器不能直接写目录，产物会留在本地录制库，可用下载取文件",
  },
  "insecure-context": {
    text: "需要加密连接才能选文件夹",
    desc: "当前地址不是加密连接，产物留在本地录制库",
    fix: "请用加密地址或本机地址打开本系统，再回来设置保存位置",
  },
};

const saveDirText = computed(() => {
  if (dirBlocker.value !== "ok") return BLOCKER_COPY[dirBlocker.value].text;
  if (pickedDirName.value) return `${pickedDirName.value}/${HXT_PATH}`;
  return `未授权 · 默认位置：系统「视频」文件夹/${HXT_PATH}`;
});

const saveDirDesc = computed(() => {
  if (dirBlocker.value !== "ok") return BLOCKER_COPY[dirBlocker.value].desc;
  if (pickedDirName.value) {
    return "录制写进该文件夹下的分层目录";
  }
  if (form.recordingSaveDir) {
    return "换设备或清站点数据后需重新授权";
  }
  return "默认在系统「视频」文件夹；未授权前只存本地库";
});

const netBusy = ref(false);
const netResult = ref<NetQuality | null>(null);
const netError = ref("");
const netElapsed = ref(0);
const netElapsedText = computed(
  () =>
    `${Math.min(netElapsed.value / 1000, NET_TEST_DURATION_MS / 1000).toFixed(1)}s / ${NET_TEST_DURATION_MS / 1000}s`,
);

const netVerdict = computed(() => {
  const r = netResult.value;
  if (!r) return "";
  if (r.level === "good") return "网络良好，可流畅开启高清卫通会议";
  if (r.level === "fair") return "网络一般，建议在会中调低分辨率或码率";
  return `网络延迟${r.label}，建议只保留音频入会`;
});

const netResultIcon = computed(() => {
  const level = netResult.value?.level;
  return level === "good"
    ? "ri-checkbox-circle-line"
    : level === "fair"
      ? "ri-error-warning-line"
      : "ri-forbid-line";
});

function formatMbps(v: number | null) {
  if (v === null) return "未测出";
  if (v >= 100) return `${Math.round(v)} Mbps`;
  if (v >= 10) return `${v.toFixed(1)} Mbps`;
  if (v >= 1) return `${v.toFixed(2)} Mbps`;
  return `${Math.round(v * 1000)} kbps`;
}

const netMetrics = computed(() => {
  const r = netResult.value;
  if (!r) return [];
  const rows = [
    { label: "到本服务上传", value: formatMbps(r.upMbps) },
    { label: "到本服务下载", value: formatMbps(r.downMbps) },
    { label: "网络延迟", value: r.rttMs === null ? "未测出" : `${r.rttMs} ms` },
    {
      label: "抖动",
      value: r.jitterMs === null ? "未测出" : `${r.jitterMs} ms`,
    },
  ];
  if (r.upstreamRttMs !== null && r.upstreamRttMs !== undefined) {
    rows.push({ label: "会议链路延迟", value: `${r.upstreamRttMs} ms` });
  }
  return rows;
});

async function runNetTest() {
  netBusy.value = true;
  netError.value = "";
  netElapsed.value = 0;
  try {
    const r = await measureNetwork("/api/v1/dicts/meeting_status", (ms) => {
      netElapsed.value = ms;
    });
    netResult.value = r;
    if (r.rttMs === null && r.downMbps === null && r.upMbps === null) {
      netError.value = "检测未完成：会议后端不可达，请检查网络";
    }
  } catch (e: any) {
    // 检测面板给人看的也得是一句能行动的话：axios 的 'Network Error' / 'timeout of 10000ms exceeded'
    // 属于研发口径，只进控制台（第 7 项：隐藏技术细节不在前端做改写，也不外泄）。
    console.error("[netTest] 测速失败", e?.name, e?.message, e);
    netError.value =
      e instanceof ApiError ? e.message : "检测失败：会议后端不可达或超时";
  } finally {
    netBusy.value = false;
  }
}

const FPS_FALLBACK = [10, 15, 20, 25, 30];
const fpsOptions = ref<number[]>([...FPS_FALLBACK]);

const form = reactive<UserSettingsVo>({
  cameraDeviceId: "",
  microphoneDeviceId: "",
  speakerDeviceId: "",
  videoResolution: "1080p",
  videoMaxFps: 30,
  videoTargetBitrateKbps: DEFAULT_VIDEO_UPLINK_KBPS,
  vbMode: "off",
  vbCustomImageUrl: "",
  faceEnhancement: 0,
  cloudRecordDefault: 1,
  recordingQuality: "high",
  recordingFps: 30,
  mirrorVideo: true,
  bgBlur: false,
  micVolume: 80,
  autoGain: true,
  noiseSuppression: true,
  recordingSaveDir: "",
});

/** 用本机摄像头 getCapabilities().frameRate 生成可选档；优先复用已打开的摄像头轨道，避免抢占设备。 */
async function probeCameraFpsOptions() {
  const applyCaps = (track: MediaStreamTrack | undefined) => {
    const caps = track?.getCapabilities?.() as
      | (MediaTrackCapabilities & {
          frameRate?: { min?: number; max?: number };
        })
      | undefined;
    const maxRaw = caps?.frameRate?.max;
    const max =
      maxRaw && Number.isFinite(maxRaw) ? Math.min(60, Math.round(maxRaw)) : 0;
    if (max < 5) return false;
    const candidates = [10, 15, 20, 25, 30, 60].filter(
      (f) => f >= 5 && f <= max,
    );
    fpsOptions.value = candidates.length
      ? candidates
      : [Math.max(5, Math.min(60, max))];
    if (!fpsOptions.value.includes(form.videoMaxFps)) {
      const want = form.videoMaxFps;
      form.videoMaxFps = fpsOptions.value.reduce((best, cur) =>
        Math.abs(cur - want) < Math.abs(best - want) ? cur : best,
      );
    }
    return true;
  };

  // 优先复用预览轨或会中正在采集的物理摄像头轨，不额外调用 getUserMedia。
  const existing =
    (previewRawTrack && previewRawTrack.readyState === "live"
      ? previewRawTrack
      : undefined) ||
    (() => {
      const t = capturedCameraTrack();
      return t && t.readyState === "live" ? t : undefined;
    })();
  if (existing && applyCaps(existing)) return;

  if (
    typeof navigator === "undefined" ||
    !navigator.mediaDevices?.getUserMedia
  ) {
    return;
  }
  let stream: MediaStream | null = null;
  try {
    const video = form.cameraDeviceId
      ? { deviceId: { ideal: form.cameraDeviceId } }
      : true;
    stream = await navigator.mediaDevices.getUserMedia({ video, audio: false });
    applyCaps(stream.getVideoTracks()[0]);
  } catch {
    /* 权限/占用：保持兜底档，不挡设置页 */
  } finally {
    stream?.getTracks().forEach((t) => t.stop());
  }
}

/* ── 视频右侧实时预览（复用摄像头数据流，切换效果不重开摄像头） ── */
const previewOpen = ref(false);
const previewStarting = ref(false);
const previewBusyText = ref("");
const previewError = ref("");
const previewNotice = ref("");
const previewMeta = ref("");
const previewVideoRef = ref<HTMLVideoElement | null>(null);
const previewFaceBoxes = ref<FaceRegion[]>([]);

const facePreviewActive = computed(
  () => previewOpen.value && faceSupported.value && form.faceEnhancement === 1,
);

let previewRawTrack: MediaStreamTrack | null = null;
let previewEnhanceSession: VideoEnhanceSession | null = null;
let previewBlurSession: BgBlurSession | null = null;
let previewOutStream: MediaStream | null = null;
let previewFaceObserver: FaceRoiObserver | null = null;
let previewSeq = 0;

function toggleVideoEnhance() {
  setVideoEnhance(!videoEnhanceEnabled.value);
}

function faceBoxStyle(box: FaceRegion) {
  const left = form.mirrorVideo ? 1 - box.x - box.width : box.x;
  return {
    left: `${(Math.max(0, left) * 100).toFixed(2)}%`,
    top: `${(Math.max(0, box.y) * 100).toFixed(2)}%`,
    width: `${(Math.min(1, box.width) * 100).toFixed(2)}%`,
    height: `${(Math.min(1, box.height) * 100).toFixed(2)}%`,
  };
}

function buildPreviewConstraints(): MediaTrackConstraints {
  const video: MediaTrackConstraints = {};
  if (form.cameraDeviceId) video.deviceId = { ideal: form.cameraDeviceId };
  if (form.videoResolution === "1080p") {
    video.width = { ideal: 1920 };
    video.height = { ideal: 1080 };
  } else if (form.videoResolution === "720p") {
    video.width = { ideal: 1280 };
    video.height = { ideal: 720 };
  } else if (form.videoResolution === "480p") {
    video.width = { ideal: 854 };
    video.height = { ideal: 480 };
  }
  if (form.videoMaxFps) {
    video.frameRate = { ideal: form.videoMaxFps, max: form.videoMaxFps };
  }
  return video;
}

function disposePreviewEffects() {
  previewFaceObserver?.stop();
  previewFaceObserver = null;
  previewFaceBoxes.value = [];

  previewBlurSession?.dispose();
  previewBlurSession = null;

  previewEnhanceSession?.dispose();
  previewEnhanceSession = null;

  if (previewOutStream) {
    previewOutStream.getTracks().forEach((t) => {
      if (t !== previewRawTrack) {
        try {
          t.stop();
        } catch {
          /* ignore */
        }
      }
    });
    previewOutStream = null;
  }
}

function stopVideoPreview() {
  previewSeq++;
  previewOpen.value = false;
  previewStarting.value = false;
  previewBusyText.value = "";
  previewError.value = "";
  previewNotice.value = "";
  previewMeta.value = "";
  disposePreviewEffects();
  if (previewVideoRef.value) {
    previewVideoRef.value.srcObject = null;
  }
  if (previewRawTrack) {
    try {
      previewRawTrack.stop();
    } catch {
      /* ignore */
    }
    previewRawTrack = null;
  }
}

async function ensurePreviewSourceTrack(
  forceRebuild = false,
): Promise<MediaStreamTrack | null> {
  if (
    !forceRebuild &&
    previewRawTrack &&
    previewRawTrack.readyState === "live"
  ) {
    return previewRawTrack;
  }

  // 先释放旧源轨，避免同一设备双开导致 NotReadableError
  disposePreviewEffects();
  if (previewRawTrack) {
    try {
      previewRawTrack.stop();
    } catch {
      /* ignore */
    }
    previewRawTrack = null;
  }

  // 优先复用会中已经打开的物理摄像头轨道（clone 独立副本，关闭预览不影响会议）
  const activeMeetingTrack = capturedCameraTrack();
  if (activeMeetingTrack && activeMeetingTrack.readyState === "live") {
    const activeDevId = activeMeetingTrack.getSettings?.().deviceId || "";
    const matchDevice =
      !form.cameraDeviceId ||
      !activeDevId ||
      activeDevId === form.cameraDeviceId;
    if (matchDevice) {
      previewRawTrack = activeMeetingTrack.clone();
      return previewRawTrack;
    }
  }

  if (
    typeof navigator === "undefined" ||
    !navigator.mediaDevices?.getUserMedia
  ) {
    throw new Error("当前浏览器不支持摄像头采集");
  }

  const stream = await navigator.mediaDevices.getUserMedia({
    video: buildPreviewConstraints(),
    audio: false,
  });
  const track = stream.getVideoTracks()[0];
  stream.getTracks().forEach((t) => {
    if (t !== track) t.stop();
  });
  if (!track) throw new Error("未获取到摄像头视频轨");
  previewRawTrack = track;
  return track;
}

async function syncPreviewFaceObserver(seq: number) {
  previewFaceObserver?.stop();
  previewFaceObserver = null;
  previewFaceBoxes.value = [];
  if (!facePreviewActive.value || !previewVideoRef.value) return;

  previewBusyText.value = "正在加载人脸识别…";
  const detector = await loadFaceDetector();
  if (
    seq !== previewSeq ||
    !facePreviewActive.value ||
    !previewVideoRef.value
  ) {
    if (seq === previewSeq) previewBusyText.value = "";
    return;
  }
  if (seq === previewSeq) previewBusyText.value = "";
  if (!detector) {
    previewNotice.value = "人脸识别模型加载失败，暂无法在预览中绘制锁定框";
    return;
  }
  previewFaceObserver = createFaceRoiObserver(
    previewVideoRef.value,
    (sample) => {
      if (seq !== previewSeq || !facePreviewActive.value) return;
      previewFaceBoxes.value = sample.regions;
    },
    () => {
      if (seq === previewSeq) {
        previewNotice.value = "人脸识别运行异常，暂无法绘制锁定框";
      }
    },
  );
}

async function applyPreviewEffects(seq: number) {
  if (!previewRawTrack || previewRawTrack.readyState !== "live") return;
  disposePreviewEffects();
  previewNotice.value = "";

  // 每次把源轨 clone 一份喂给处理器，dispose 时绝不伤及底层 previewRawTrack
  let currentTrack: MediaStreamTrack = previewRawTrack.clone();

  if (videoEnhanceEnabled.value) {
    previewBusyText.value = "正在应用画质降噪…";
    try {
      const enhanced = await createVideoEnhanceTrack(currentTrack, {
        fps: form.videoMaxFps,
      });
      if (seq !== previewSeq) {
        enhanced?.dispose();
        return;
      }
      if (enhanced) {
        previewEnhanceSession = enhanced;
        currentTrack = enhanced.track;
      }
    } catch {
      /* 降噪失败时保持原轨 */
    }
  }

  if (BG_BLUR_AVAILABLE && form.vbMode === "blur") {
    previewBusyText.value = "正在加载背景虚化…";
    try {
      const blurred = await createBgBlurTrack(currentTrack, {
        fps: form.videoMaxFps,
        onDegrade: (reason) => {
          if (seq === previewSeq) previewNotice.value = reason;
        },
      });
      if (seq !== previewSeq) {
        blurred?.dispose();
        return;
      }
      if (blurred) {
        previewBlurSession = blurred;
        currentTrack = blurred.track;
      }
    } catch {
      if (seq === previewSeq)
        previewNotice.value = "背景虚化初始化异常，已按原始画面预览";
    }
  }

  if (seq !== previewSeq) return;
  previewBusyText.value = "";

  const outStream = new MediaStream([currentTrack]);
  previewOutStream = outStream;
  await nextTick();
  const el = previewVideoRef.value;
  if (!el || seq !== previewSeq) return;
  el.srcObject = outStream;
  try {
    await el.play();
  } catch {
    /* 自动播放被拦时忽略 */
  }

  const s = previewRawTrack.getSettings?.();
  if (s?.width && s?.height) {
    const fps = s.frameRate ? Math.round(s.frameRate) : form.videoMaxFps;
    previewMeta.value = `${s.width}×${s.height}${fps ? ` · ${fps}fps` : ""}`;
  }

  await syncPreviewFaceObserver(seq);
}

async function startVideoPreview(forceRebuild = false) {
  const seq = ++previewSeq;
  previewOpen.value = true;
  previewStarting.value = true;
  previewError.value = "";
  previewNotice.value = "";
  try {
    await ensurePreviewSourceTrack(forceRebuild);
    if (seq !== previewSeq) return;
    await enumerateDevices();
    await applyPreviewEffects(seq);
  } catch (e: any) {
    if (seq !== previewSeq) return;
    const name = e?.name || "";
    if (name === "NotAllowedError" || name === "SecurityError") {
      previewError.value = "未获得摄像头权限，请在浏览器地址栏允许访问";
    } else if (name === "NotReadableError" || name === "AbortError") {
      previewError.value = "摄像头正被其他程序占用，请关闭占用软件后重试";
    } else if (name === "NotFoundError") {
      previewError.value = "未检测到可用摄像头";
    } else {
      previewError.value = e?.message || "无法打开摄像头预览，请重试";
    }
  } finally {
    if (seq === previewSeq) previewStarting.value = false;
  }
}

function togglePreview() {
  if (previewOpen.value) {
    stopVideoPreview();
  } else {
    void startVideoPreview(false);
  }
}

// 切换 Tab 离开「会议功能」时自动关闭预览，释放摄像头占用
watch(activeTab, (t) => {
  if (t !== "meeting" && previewOpen.value) stopVideoPreview();
});

// 切换背景虚化 / 画质降噪：直接复用已有 previewRawTrack，不重开摄像头
watch(
  () => [form.vbMode, videoEnhanceEnabled.value],
  () => {
    if (!previewOpen.value || hydrating || !previewRawTrack) return;
    const seq = ++previewSeq;
    void applyPreviewEffects(seq);
  },
);

// 切换人脸增强：仅启停人脸框检测，不打断视频流
watch(
  () => [form.faceEnhancement, faceSupported.value],
  () => {
    if (!previewOpen.value || hydrating) return;
    void syncPreviewFaceObserver(previewSeq);
  },
);

// 切换摄像头 / 分辨率 / 帧率：仅在预览开启时平滑重建源轨
watch(
  () => [form.cameraDeviceId, form.videoResolution, form.videoMaxFps],
  () => {
    if (!previewOpen.value || hydrating) return;
    void startVideoPreview(true);
  },
);

async function load() {
  hydrating = true;
  const p = await loadPreferences(true);
  if (p) Object.assign(form, p);
  await loadFaceSupport();
  await probeCameraFpsOptions();
  lastSaved = { ...form };
  pickedDirName.value = await getRecordingDirName();
  await nextTick();
  hydrating = false;
}

/** 只有"用户按了取消"该静默；其余一律说清卡在哪 —— 从前这里吞掉一切，浏览器拒绝时就是"点了没反应"。 */
function dirPickerFailureCopy(e: unknown): string {
  if (e instanceof DirPickerBlockedError) return BLOCKER_COPY[e.blocker].fix;
  return "选择文件夹没成功，产物会先留在本地录制库";
}

async function changePath() {
  try {
    const name = await pickRecordingDir();
    pickedDirName.value = name;
    form.recordingSaveDir = name;
  } catch (e) {
    if (e instanceof DOMException && e.name === "AbortError") return;
    // 浏览器拒绝在这一层开选择器：不解释、不让人自己去开窗口，直接改走顶层小窗。
    // "哪种嵌入形态会被拒"是浏览器策略、我们说了不算，所以不在事前赌它，撞上了就地换路。
    if (e instanceof DOMException && e.name === "SecurityError") {
      openDirPickerWindow();
      return;
    }
    ElMessage.error(dirPickerFailureCopy(e));
  }
}

let pickerWinTimer: number | null = null;

/**
 * 被别的页面嵌着时，"选文件夹"这一步只能在顶层窗口做（浏览器不允许子帧打开选择器）。
 * 所以点一下就直接把那个小窗开出来，而不是先报一句错让人自己去想办法 —— 子帧里读写盘是通的，
 * 缺的只有这个选择器。
 */
function openDirPickerWindow() {
  const win = window.open(
    new URL(sitePath("/recording-dir-picker"), location.href).href,
    "conference-dir-picker",
    "width=430,height=250",
  );
  if (!win) {
    ElMessage.error("浏览器拦住了这个窗口，请允许弹出后重试");
    return;
  }
  win.focus();
  if (pickerWinTimer !== null) window.clearInterval(pickerWinTimer);
  pickerWinTimer = window.setInterval(() => {
    if (!win.closed) return;
    if (pickerWinTimer !== null) window.clearInterval(pickerWinTimer);
    pickerWinTimer = null;
    void adoptPickedDir();
  }, 400);
}

/** 小窗把句柄写进同源 IndexedDB 后就关了；这里只把它读回来，不另存第二份。 */
async function adoptPickedDir() {
  const name = await getRecordingDirName();
  if (!name || name === pickedDirName.value) return;
  pickedDirName.value = name;
  form.recordingSaveDir = name;
  ElMessage.success(`保存位置已更新：${name}`);
}

async function resetPath() {
  await clearRecordingDir();
  pickedDirName.value = null;
  // 本机授权已取消，账号里那条目录名就不再代表一个能用的位置，一并清掉
  form.recordingSaveDir = "";
}

function queueSave() {
  if (saveTimer !== null) window.clearTimeout(saveTimer);
  saveTimer = window.setTimeout(() => {
    saveTimer = null;
    void flushSave();
  }, AUTOSAVE_DEBOUNCE_MS);
}

function toggleFace() {
  if (!faceSupported.value) return;
  form.faceEnhancement = form.faceEnhancement === 1 ? 0 : 1;
}

async function flushSave() {
  try {
    await savePreferences({ ...form });
    lastSaved = { ...form };
    // grouping 让连点同一项时提示只留一条；后端 msg 才是失败时给用户的那句话。
    ElMessage.success({ message: "设置已更新", grouping: true });
  } catch {
    /* 后端 msg 由拦截器弹一次，这里不改写文案；值回滚到上一次真正保存成功的快照 */
    if (lastSaved) {
      hydrating = true;
      Object.assign(form, lastSaved);
      await nextTick();
      hydrating = false;
    }
  }
}

// 改了设备就重新枚举，保证下拉里的标签与真实设备一致；换摄像头后重探帧率档。
watch(
  () => [form.cameraDeviceId, form.microphoneDeviceId],
  async () => {
    await enumerateDevices();
  },
);
watch(
  () => form.cameraDeviceId,
  async () => {
    if (hydrating) return;
    await probeCameraFpsOptions();
  },
);

// 任意一项变更 → 防抖 → 落库；滑杆连续拖动只会存最后一次
watch(form, () => {
  if (!hydrating) queueSave();
});

onMounted(async () => {
  dirBlocker.value = dirPickerBlocker();
  crossOriginFrame.value = inCrossOriginFrame();
  try {
    await load();
  } finally {
    // 装载失败也必须解除闸门，否则这一页的自动保存从此再也不触发
    await nextTick();
    hydrating = false;
  }
  await enumerateDevices();
});

// ── 麦克风输入测试 & 扬声器音量测试 ──
const micTesting = ref(false);
const micLevelPct = ref(0);
const speakerTesting = ref(false);
let micTestStream: MediaStream | null = null;
let micTestCtx: AudioContext | null = null;
let micTestRaf: number | null = null;

function stopMicTest() {
  if (micTestRaf !== null) {
    cancelAnimationFrame(micTestRaf);
    micTestRaf = null;
  }
  micTestStream?.getTracks().forEach((t) => t.stop());
  micTestStream = null;
  void micTestCtx?.close().catch(() => undefined);
  micTestCtx = null;
  micTesting.value = false;
  micLevelPct.value = 0;
}

async function toggleMicTest() {
  if (micTesting.value) {
    stopMicTest();
    return;
  }
  if (!navigator.mediaDevices?.getUserMedia) {
    ElMessage.warning("当前浏览器不支持麦克风测试");
    return;
  }
  try {
    const audioConstraint: MediaTrackConstraints | boolean =
      form.microphoneDeviceId
        ? { deviceId: { exact: form.microphoneDeviceId } }
        : true;
    micTestStream = await navigator.mediaDevices.getUserMedia({
      audio: audioConstraint,
      video: false,
    });
    const ctx = new AudioContext();
    micTestCtx = ctx;
    const src = ctx.createMediaStreamSource(micTestStream);
    const analyser = ctx.createAnalyser();
    analyser.fftSize = 256;
    src.connect(analyser);
    const buf = new Uint8Array(analyser.frequencyBinCount);
    micTesting.value = true;
    const tick = () => {
      if (!micTesting.value) return;
      analyser.getByteTimeDomainData(buf);
      let sum = 0;
      for (let i = 0; i < buf.length; i++) {
        const v = (buf[i] - 128) / 128;
        sum += v * v;
      }
      const rms = Math.sqrt(sum / buf.length);
      micLevelPct.value = Math.min(100, Math.round(rms * 260));
      micTestRaf = requestAnimationFrame(tick);
    };
    tick();
  } catch {
    stopMicTest();
    ElMessage.error("无法打开所选麦克风，请检查权限或更换设备");
  }
}

const speakerVolume = computed({
  get: () => getSpeakerVolume(),
  set: (v: number) => {
    setSpeakerVolume(v);
  },
});
const speakerTestRemain = ref(20);
let speakerTestCtx: AudioContext | null = null;
let speakerTestAudio: HTMLAudioElement | null = null;
let speakerTestMasterGain: GainNode | null = null;
let speakerTestTimer: number | null = null;
let speakerTestEndTimer: number | null = null;

watch(speakerVolume, (clamped) => {
  if (speakerTestAudio) {
    speakerTestAudio.volume = clamped / 100;
  }
  if (speakerTestMasterGain && speakerTestCtx) {
    speakerTestMasterGain.gain.setTargetAtTime(
      Math.max(0.0001, (clamped / 100) * 0.42),
      speakerTestCtx.currentTime,
      0.03,
    );
  }
});

function stopSpeakerTest() {
  if (speakerTestTimer !== null) {
    window.clearInterval(speakerTestTimer);
    speakerTestTimer = null;
  }
  if (speakerTestEndTimer !== null) {
    window.clearTimeout(speakerTestEndTimer);
    speakerTestEndTimer = null;
  }
  if (speakerTestAudio) {
    speakerTestAudio.pause();
    speakerTestAudio.srcObject = null;
    speakerTestAudio = null;
  }
  speakerTestMasterGain = null;
  if (speakerTestCtx) {
    void speakerTestCtx.close().catch(() => undefined);
    speakerTestCtx = null;
  }
  speakerTesting.value = false;
  speakerTestRemain.value = 20;
}

// 测试音要和会议里用同一只扬声器：点名了就用点名的；选「默认」时与会中一样自动挑本机有效口，
// 而不是让浏览器走系统默认（那可能是没有喇叭的 HDMI）。
async function routeTestAudio(el: HTMLAudioElement & { setSinkId?: (id: string) => Promise<void> }) {
  if (typeof el.setSinkId !== "function") return;
  const list = await navigator.mediaDevices.enumerateDevices().catch(() => [] as MediaDeviceInfo[]);
  const sink = pickPreferredSpeakerId(list, form.speakerDeviceId).deviceId;
  try {
    await el.setSinkId(sink);
  } catch {
    // 降级到系统默认输出
  }
}

// 测试进行中换了设备：立刻切过去，不用先停再点。
watch(
  () => form.speakerDeviceId,
  () => {
    if (speakerTestAudio) void routeTestAudio(speakerTestAudio);
  },
);
watch(
  () => form.microphoneDeviceId,
  async () => {
    if (hydrating || !micTesting.value) return;
    stopMicTest();
    await toggleMicTest();
  },
);

/**
 * 20 秒温暖电钢琴卡农风测试曲（D 大调，120 BPM，10 小节 = 20s）：
 * 零外链依赖，支持 setSinkId 精准路由到所选扬声器，并实时响应音频音量滑块。
 */
async function toggleSpeakerTest() {
  if (speakerTesting.value) {
    stopSpeakerTest();
    return;
  }
  speakerTesting.value = true;
  speakerTestRemain.value = 20;

  try {
    const ctx = new AudioContext();
    speakerTestCtx = ctx;
    const dest = ctx.createMediaStreamDestination();

    // 柔和低通 + 轻度空间回声，让电钢琴音色更温润不刺耳
    const masterGain = ctx.createGain();
    masterGain.gain.setValueAtTime(
      Math.max(0.0001, (speakerVolume.value / 100) * 0.42),
      ctx.currentTime,
    );
    speakerTestMasterGain = masterGain;

    const toneFilter = ctx.createBiquadFilter();
    toneFilter.type = "lowpass";
    toneFilter.frequency.setValueAtTime(2600, ctx.currentTime);
    toneFilter.Q.setValueAtTime(0.7, ctx.currentTime);

    const delay = ctx.createDelay(0.6);
    delay.delayTime.setValueAtTime(0.28, ctx.currentTime);
    const delayFeedback = ctx.createGain();
    delayFeedback.gain.setValueAtTime(0.22, ctx.currentTime);
    const delayWet = ctx.createGain();
    delayWet.gain.setValueAtTime(0.18, ctx.currentTime);

    toneFilter.connect(masterGain);
    toneFilter.connect(delay);
    delay.connect(delayFeedback);
    delayFeedback.connect(delay);
    delay.connect(delayWet);
    delayWet.connect(masterGain);
    masterGain.connect(dest);

    const midiToFreq = (m: number) => 440 * Math.pow(2, (m - 69) / 12);

    const playPianoNote = (
      midi: number,
      startTime: number,
      duration: number,
      velocity = 0.5,
    ) => {
      const freq = midiToFreq(midi);
      const noteGain = ctx.createGain();
      noteGain.gain.setValueAtTime(0.0001, startTime);
      noteGain.gain.linearRampToValueAtTime(velocity, startTime + 0.018);
      noteGain.gain.exponentialRampToValueAtTime(
        velocity * 0.32,
        startTime + Math.min(duration * 0.65, 0.55),
      );
      noteGain.gain.exponentialRampToValueAtTime(0.0001, startTime + duration);

      // 基音 sine + 柔和二次泛音 triangle 模拟电钢琴音色
      const osc1 = ctx.createOscillator();
      osc1.type = "sine";
      osc1.frequency.setValueAtTime(freq, startTime);

      const osc2 = ctx.createOscillator();
      osc2.type = "triangle";
      osc2.frequency.setValueAtTime(freq * 2, startTime);
      const osc2Gain = ctx.createGain();
      osc2Gain.gain.setValueAtTime(0.16, startTime);

      osc1.connect(noteGain);
      osc2.connect(osc2Gain);
      osc2Gain.connect(noteGain);
      noteGain.connect(toneFilter);

      osc1.start(startTime);
      osc2.start(startTime);
      osc1.stop(startTime + duration + 0.05);
      osc2.stop(startTime + duration + 0.05);
    };

    const beat = 0.5; // 120 BPM，每拍 0.5s，每小节 2.0s，10 小节 = 20.0s
    const t0 = ctx.currentTime + 0.06;

    // 卡农经典 8 小节和弦进行 + 2 小节温暖收尾（D - A - Bm - F#m - G - D - G - A - G - Dmaj7）
    const bars: Array<{
      bass: number;
      arp: number[];
      melody: Array<[number, number, number]>; // [beatOffset, midi, durationBeats]
    }> = [
      {
        bass: 50,
        arp: [62, 66, 69, 74],
        melody: [
          [0, 78, 2.0],
          [2, 76, 1.0],
          [3, 74, 1.0],
        ],
      },
      {
        bass: 45,
        arp: [57, 61, 64, 69],
        melody: [
          [0, 73, 2.0],
          [2, 74, 1.0],
          [3, 76, 1.0],
        ],
      },
      {
        bass: 47,
        arp: [59, 62, 66, 71],
        melody: [
          [0, 74, 2.0],
          [2, 71, 1.0],
          [3, 73, 1.0],
        ],
      },
      {
        bass: 42,
        arp: [54, 57, 61, 66],
        melody: [
          [0, 69, 2.0],
          [2, 71, 1.0],
          [3, 73, 1.0],
        ],
      },
      {
        bass: 43,
        arp: [55, 59, 62, 67],
        melody: [
          [0, 71, 1.5],
          [1.5, 74, 0.5],
          [2, 76, 1.0],
          [3, 74, 1.0],
        ],
      },
      {
        bass: 50,
        arp: [62, 66, 69, 74],
        melody: [
          [0, 78, 1.5],
          [1.5, 76, 0.5],
          [2, 74, 1.0],
          [3, 73, 1.0],
        ],
      },
      {
        bass: 43,
        arp: [55, 59, 62, 67],
        melody: [
          [0, 71, 1.0],
          [1, 74, 1.0],
          [2, 79, 1.0],
          [3, 78, 1.0],
        ],
      },
      {
        bass: 45,
        arp: [57, 61, 64, 69],
        melody: [
          [0, 76, 2.0],
          [2, 73, 1.0],
          [3, 76, 1.0],
        ],
      },
      {
        bass: 43,
        arp: [55, 59, 62, 67],
        melody: [
          [0, 74, 1.5],
          [1.5, 76, 0.5],
          [2, 78, 2.0],
        ],
      },
      { bass: 50, arp: [62, 66, 69, 73], melody: [[0, 74, 3.8]] },
    ];

    bars.forEach((bar, barIdx) => {
      const barStart = t0 + barIdx * 4 * beat;
      // 温暖低音长音
      playPianoNote(bar.bass, barStart, 3.8 * beat, 0.34);
      // 轻柔分解和弦
      bar.arp.forEach((n, idx) => {
        playPianoNote(n, barStart + idx * beat, 1.6 * beat, 0.24);
      });
      // 主旋律
      bar.melody.forEach(([off, midi, dur]) => {
        playPianoNote(midi, barStart + off * beat, dur * beat * 1.15, 0.42);
      });
    });

    const audio = document.createElement("audio");
    audio.srcObject = dest.stream;
    audio.volume = speakerVolume.value / 100;
    speakerTestAudio = audio;

    const sinkEl = audio as HTMLAudioElement & {
      setSinkId?: (id: string) => Promise<void>;
    };
    await routeTestAudio(sinkEl);

    await audio.play().catch(() => undefined);

    const startedAt = Date.now();
    speakerTestTimer = window.setInterval(() => {
      const elapsed = Math.floor((Date.now() - startedAt) / 1000);
      speakerTestRemain.value = Math.max(0, 20 - elapsed);
    }, 250);

    speakerTestEndTimer = window.setTimeout(() => {
      stopSpeakerTest();
    }, 20200);
  } catch {
    stopSpeakerTest();
    ElMessage.error("扬声器测试播放失败，请检查输出设备");
  }
}

// 防抖窗口内就切走页面会丢改动，卸载时立刻补存一次，并释放摄像头预览
onBeforeUnmount(() => {
  stopMicTest();
  stopSpeakerTest();
  stopVideoPreview();
  if (pickerWinTimer !== null) {
    window.clearInterval(pickerWinTimer);
    pickerWinTimer = null;
  }
  if (saveTimer !== null) {
    window.clearTimeout(saveTimer);
    saveTimer = null;
    void flushSave();
  }
});
</script>

<style scoped>
.settings-page {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  width: 100%;
  max-width: none;
  padding: 16px 20px 0;
  box-sizing: border-box;
}

.settings-page.has-video-preview {
  /* 预览展开时仍铺满内容区，不再人为限宽留白 */
  max-width: none;
}

.page-head {
  flex: 0 0 auto;
  width: 100%;
  margin-bottom: 12px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--border-color);
}

.page-head-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: nowrap;
}

.page-head h2 {
  margin: 0;
  font-size: 24px;
  font-weight: 700;
  color: var(--text-primary);
}

.settings-tabs {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 4px;
  border-radius: 11px;
  background: var(--bg-input);
  border: 1px solid var(--border-color);
  flex-shrink: 0;
}

.settings-tab {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  height: 34px;
  padding: 0 14px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--text-secondary);
  font-size: 13.5px;
  font-weight: 500;
  cursor: pointer;
  white-space: nowrap;
  transition:
    background 0.16s,
    color 0.16s,
    box-shadow 0.16s;
}

.settings-tab i {
  font-size: 15px;
}

.settings-tab:hover {
  color: var(--text-primary);
}

.settings-tab.active {
  background: var(--bg-card);
  color: var(--primary-text, var(--primary));
  font-weight: 500;
  box-shadow: 0 1px 4px rgba(15, 23, 42, 0.08);
}

.settings-body {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overflow-x: hidden;
  display: flex;
  flex-direction: column;
  padding-bottom: 28px;
  scrollbar-gutter: stable;
}

/* 原型是"整页浅底 + 分区之间一条发丝线"，不是每块一个卡片盒 */
.settings-section {
  padding: 12px 0;
  border-bottom: 1px solid var(--border-color);
}

.settings-section:last-child {
  border-bottom: 0;
}

.section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 8px;
}

.section-head .section-title {
  margin: 0;
}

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
  font-weight: 400;
  flex-shrink: 0;
}

/* ── 视频预览按钮与左右布局 ── */
.preview-toggle-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 34px;
  padding: 0 14px;
  border-radius: 9px;
  border: 1px solid var(--primary);
  background: var(--primary-soft, rgba(22, 93, 255, 0.1));
  color: var(--primary-text, var(--primary));
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.16s;
}

.preview-toggle-btn:hover:not(:disabled) {
  background: var(--primary);
  color: #fff;
}

.preview-toggle-btn.active {
  background: var(--primary);
  color: #fff;
}

.preview-toggle-btn:disabled {
  opacity: 0.65;
  cursor: wait;
}
.preview-toggle-btn.in-use:disabled {
  cursor: not-allowed;
  background: var(--bg-input);
  border-color: var(--border-color);
  color: var(--text-muted);
}

.video-layout {
  display: block;
}

.video-layout.with-preview {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 390px;
  gap: 28px;
  align-items: start;
}

.video-controls {
  min-width: 0;
}

.video-preview-pane {
  position: sticky;
  top: 16px;
}

.vp-card {
  padding: 14px;
  border-radius: 14px;
  background: var(--bg-card);
  border: 1px solid var(--border-color);
  box-shadow: 0 6px 22px rgba(15, 23, 42, 0.08);
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.vp-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.vp-title {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  font-size: 13.5px;
  font-weight: 600;
  color: var(--text-primary);
}

.vp-live-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #22c55e;
  box-shadow: 0 0 0 3px rgba(34, 197, 94, 0.22);
}

.vp-meta {
  font-size: 11.5px;
  padding: 2px 8px;
  border-radius: 999px;
  background: var(--bg-input);
  color: var(--text-muted);
  font-variant-numeric: tabular-nums;
}

.vp-stage {
  position: relative;
  width: 100%;
  aspect-ratio: 16 / 9;
  border-radius: 10px;
  overflow: hidden;
  background: #0f172a;
}

.vp-video {
  width: 100%;
  height: 100%;
  object-fit: contain;
  display: block;
  background: #0f172a;
}

.vp-video.is-mirror {
  transform: scaleX(-1);
}

.vp-face-layer {
  position: absolute;
  inset: 0;
  pointer-events: none;
}

.vp-face-box {
  position: absolute;
  border: 2px solid #38bdf8;
  border-radius: 10px;
  box-shadow:
    0 0 0 1px rgba(15, 23, 42, 0.45),
    inset 0 0 18px rgba(56, 189, 248, 0.14);
  backdrop-filter: brightness(1.06) contrast(1.05);
  transition:
    left 0.14s linear,
    top 0.14s linear,
    width 0.14s linear,
    height 0.14s linear;
}

.vp-face-tag {
  position: absolute;
  left: 0;
  top: -22px;
  padding: 1px 7px;
  border-radius: 5px;
  background: rgba(14, 165, 233, 0.9);
  color: #fff;
  font-size: 11px;
  font-weight: 600;
  white-space: nowrap;
}

.vp-overlay-badge {
  position: absolute;
  left: 10px;
  bottom: 10px;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  border-radius: 999px;
  background: rgba(15, 23, 42, 0.78);
  color: #f8fafc;
  font-size: 12px;
  backdrop-filter: blur(6px);
}

.vp-error-mask {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 10px;
  padding: 16px;
  text-align: center;
  background: rgba(15, 23, 42, 0.92);
  color: #e2e8f0;
}

.vp-error-mask i {
  font-size: 28px;
  color: #f87171;
}

.vp-error-mask p {
  margin: 0;
  font-size: 12.5px;
  line-height: 1.5;
}

.vp-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.vp-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 3px 9px;
  border-radius: 999px;
  font-size: 11.5px;
  font-weight: 500;
  background: var(--bg-input);
  color: var(--text-muted);
  border: 1px solid var(--border-color);
}

.vp-chip.on {
  background: var(--primary-soft, rgba(22, 93, 255, 0.12));
  color: var(--primary-text, var(--primary));
  border-color: rgba(22, 93, 255, 0.28);
  font-weight: 600;
}

.vp-notice {
  margin: 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--warning-text, #d97706);
}

.vp-tip {
  margin: 0;
  font-size: 12px;
  line-height: 1.55;
  color: var(--text-muted);
}

.spin {
  display: inline-block;
  animation: settings-spin 0.9s linear infinite;
}

@keyframes settings-spin {
  to {
    transform: rotate(360deg);
  }
}

@media (max-width: 1024px) {
  .video-layout.with-preview {
    grid-template-columns: 1fr;
  }
  .video-preview-pane {
    position: static;
    order: -1;
  }
}

.setting-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  padding: 14px 0;
}

.setting-left {
  display: flex;
  flex-direction: column;
  gap: 4px;
  flex: 1;
  min-width: 0;
}

.setting-label {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  color: var(--text-primary);
  font-weight: 600;
}

.setting-desc {
  font-size: 12px;
  color: var(--text-muted);
}

.setting-right {
  flex-shrink: 0;
}

.setting-input {
  width: 140px;
  height: 26px;
  padding: 0 8px;
  border: 1px solid var(--border-color);
  border-radius: var(--radius);
  background: var(--bg-card);
  color: var(--text-primary);
  font-size: 13px;
}
.setting-input:focus {
  outline: none;
  border-color: var(--primary);
}

.setting-value {
  font-size: 14px;
  color: var(--text-secondary);
}

.setting-select {
  width: 260px;
  height: 42px;
  padding: 0 12px;
  background: var(--bg-input);
  border: 1px solid var(--border-color);
  border-radius: 11px;
  color: var(--text-primary);
  font-size: 14px;
  outline: none;
}

.setting-select:focus {
  border-color: var(--primary);
}

.volume-control {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 260px;
}

.volume-slider {
  flex: 1;
  accent-color: var(--primary);
}

.volume-value {
  font-size: 14px;
  color: var(--text-secondary);
  min-width: 40px;
  text-align: right;
}

.location-row {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 12px;
  max-width: 560px;
}

.location-path {
  font-size: 13px;
  color: var(--text-secondary);
  font-family: monospace;
  line-height: 1.6;
  text-align: right;
  overflow-wrap: anywhere;
}

/* 未授权时这里是一句中文说明，不是路径，别用等宽字体装成路径 */
.location-path.unset {
  font-family: inherit;
  font-size: 12px;
  color: var(--warning-text);
  white-space: normal;
  line-height: 1.5;
}

.btn-ghost {
  padding: 8px 16px;
  background: var(--bg-hover);
  border: 1px solid var(--border-color);
  border-radius: 10px;
  color: var(--text-primary);
  font-size: 13px;
  white-space: nowrap;
  cursor: pointer;
}

.btn-primary {
  height: 42px;
  padding: 0 20px;
  background: var(--primary);
  border: none;
  border-radius: 11px;
  color: #fff;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
}

.btn-primary:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.toggle-switch {
  width: 44px;
  height: 26px;
  border-radius: 9999px;
  background: var(--border-color);
  position: relative;
  cursor: pointer;
  transition: background 0.2s;
}

.toggle-switch::after {
  content: "";
  position: absolute;
  width: 20px;
  height: 20px;
  border-radius: 50%;
  background: #fff;
  top: 3px;
  left: 3px;
  transition: transform 0.2s;
}

.toggle-switch.on {
  background: var(--primary);
}

.toggle-switch.on::after {
  transform: translateX(18px);
}

.toggle-switch.disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.todo-tag {
  padding: 1px 6px;
  border-radius: 6px;
  background: var(--bg-hover);
  border: 1px solid var(--border-color);
  color: var(--text-muted);
  font-size: 11px;
  font-weight: 400;
}

.net-hint {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 12px;
  padding: 12px 16px;
  border-radius: 12px;
  background: var(--bg-input);
  border: 1px solid var(--border-color);
  font-size: 13px;
  color: var(--text-secondary);
}

.net-hint.good {
  background: rgba(34, 197, 94, 0.1);
  border-color: rgba(34, 197, 94, 0.35);
  color: var(--success-text);
}

.net-hint.fair {
  background: rgba(255, 152, 0, 0.1);
  border-color: rgba(255, 152, 0, 0.35);
  color: var(--orange);
}

.net-hint.poor {
  background: rgba(239, 68, 68, 0.1);
  border-color: rgba(239, 68, 68, 0.35);
  color: var(--danger-text);
}

.net-metrics {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 12px;
  margin-top: 12px;
}

.net-metric {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 14px 16px;
  border-radius: 12px;
  background: var(--bg-input);
  border: 1px solid var(--border-color);
}

.net-metric-label {
  font-size: 12px;
  color: var(--text-muted);
}

.net-metric-value {
  font-size: 18px;
  font-weight: 700;
  color: var(--text-primary);
}

.net-note {
  margin: 10px 0 0;
  font-size: 12px;
  color: var(--text-muted);
}

.avatar-right {
  display: flex;
  align-items: center;
  gap: 10px;
}

.avatar-preview {
  width: 56px;
  height: 56px;
  border-radius: 50%;
  overflow: hidden;
  flex-shrink: 0;
  background: var(--primary-soft);
  border: 1px solid var(--border-color);
  display: flex;
  align-items: center;
  justify-content: center;
}

.avatar-preview img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.avatar-preview em {
  font-style: normal;
  font-size: 22px;
  font-weight: 600;
  line-height: 1;
  color: var(--primary-text);
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 100%;
  transform: translateY(0.5px);
}

@media (max-width: 767px) {
  .settings-page {
    padding: 12px 14px 0;
    max-width: none;
  }

  .settings-body {
    padding-bottom: calc(16px + var(--safe-bottom, 0px));
  }

  .page-head-row {
    flex-wrap: wrap;
  }

  .page-head h2 {
    font-size: 20px;
  }

  .settings-section {
    padding: 6px 0;
  }

  .setting-row {
    flex-wrap: wrap;
    align-items: center;
    gap: 10px 12px;
    padding: 12px 0;
  }

  /* 手机只保留标签与控件；解释性小字藏起来，状态类文案（is-value）仍显示 */
  .setting-desc:not(.is-value) {
    display: none;
  }
  .setting-desc.is-value {
    font-size: 12px;
    line-height: 1.35;
  }
  .setting-left {
    gap: 2px;
    flex: 1 1 auto;
    min-width: 0;
  }
  .setting-right {
    max-width: 100%;
  }
  .vp-tip,
  .vp-notice {
    font-size: 11px;
  }

  /* 本地录制路径 / 上次登录：改上下排布，避免路径与按钮挤成一团 */
  .setting-row:has(.location-row),
  .setting-row:has(.login-audit-right),
  .setting-row:has(.avatar-right) {
    flex-direction: column;
    align-items: stretch;
    gap: 10px;
  }
  .location-row {
    width: 100%;
    max-width: none;
    flex-wrap: wrap;
    justify-content: flex-start;
    gap: 8px;
  }
  .location-path {
    flex: 1 1 100%;
    text-align: left;
    word-break: break-all;
  }
  .location-row .btn-ghost {
    padding: 6px 12px;
    font-size: 12px;
  }
  .login-audit-right {
    width: 100%;
    justify-content: flex-start;
  }
  .audit-chip {
    max-width: 100%;
  }
  .audit-chip.is-loc {
    white-space: normal;
    overflow-wrap: anywhere;
    word-break: break-word;
    line-height: 1.4;
  }
}
.audio-test-right {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 8px;
}
.audio-test-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  justify-content: flex-end;
}
.audio-test-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 42px;
  padding: 0 12px;
  border-radius: 10px;
  border: 1px solid var(--border-color);
  background: var(--bg-input);
  color: var(--text-primary);
  font-size: 13px;
  cursor: pointer;
  white-space: nowrap;
  transition:
    border-color 0.18s ease,
    background-color 0.18s ease,
    color 0.18s ease;
}
.audio-test-btn:hover:not(:disabled) {
  border-color: var(--primary);
  color: var(--primary-text);
}
.audio-test-btn.active {
  border-color: var(--danger);
  background: rgba(239, 68, 68, 0.1);
  color: var(--danger-text);
}
.audio-test-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
.mic-meter {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 260px;
}
.mic-meter-track {
  flex: 1;
  height: 8px;
  border-radius: 999px;
  background: var(--bg-input);
  border: 1px solid var(--border-soft);
  overflow: hidden;
}
.mic-meter-fill {
  height: 100%;
  background: linear-gradient(90deg, #22c55e, #10b981);
  border-radius: 999px;
  transition: width 0.08s linear;
}
.mic-meter-val {
  width: 36px;
  text-align: right;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
  color: var(--text-secondary);
}
.volume-pair-row {
  display: grid !important;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 20px;
  align-items: center;
}
.volume-pair-cell {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  min-width: 0;
}
.login-audit-right {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: 8px;
}
.audit-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 5px 10px;
  border-radius: 8px;
  background: var(--bg-soft);
  border: 1px solid var(--border-color);
  color: var(--text-primary);
  font-size: 12px;
  font-family: "SFMono-Regular", ui-monospace, Menlo, Consolas, monospace;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.audit-chip i {
  color: var(--primary-text);
  font-size: 14px;
}
.audit-chip.is-loc {
  font-family: inherit;
}
.volume-pair-cell + .volume-pair-cell {
  padding-left: 20px;
  border-left: 1px solid var(--border-soft);
}
.volume-pair-cell .volume-control {
  min-width: 150px;
}
@media (max-width: 767px) {
  .volume-pair-row {
    grid-template-columns: 1fr;
    gap: 14px;
  }
  .volume-pair-cell + .volume-pair-cell {
    padding-left: 0;
    padding-top: 14px;
    border-left: none;
    border-top: 1px solid var(--border-soft);
  }
}
</style>
