import { ref } from 'vue'
import { primeMicrophoneMeter, sharedMicrophoneMeter } from '@/composables/useMediaSettings'

// 讲话检测：本地能量阈值。成员表上「我」这一格只看这个结果，不看云端字幕。
// 时域数组必须等于 fftSize。用 frequencyBinCount（一半）时，getByteTimeDomainData
// 每帧都抛 IndexSizeError，循环当场死掉，人在说话成员表也一直不亮。
const RMS_THRESHOLD = 0.012
const LEVEL_THRESHOLD = 0.02
const FFT_SIZE = 512

export function useSpeaking(onToggle?: (speaking: boolean) => void) {
  const speakingSelf = ref(false)
  let ctx: AudioContext | null = null
  let analyser: AnalyserNode | null = null
  let source: MediaStreamAudioSourceNode | null = null
  let sink: GainNode | null = null
  let monitor: MediaStreamTrack | null = null
  let buf: Uint8Array | null = null
  let readLevel: (() => Promise<number>) | null = null
  let raf = 0
  let quietSince = 0
  let level = 0
  let levelAt = 0
  let levelBusy = false

  function setSpeaking(next: boolean) {
    if (speakingSelf.value === next) return
    speakingSelf.value = next
    onToggle?.(next)
  }

  function start(stream: MediaStream | null, outboundLevel?: () => Promise<number>) {
    const track = stream?.getAudioTracks().find((t) => t.readyState === 'live' && t.enabled)
    if (!track) return
    stop()
    readLevel = outboundLevel || null
    try {
      primeMicrophoneMeter()
      // 分析克隆轨，并且只把克隆接到静音输出。正在推流的那条不能进 AudioContext.destination，
      // 否则回声消除会把说话声消掉。分析图完全不接到输出时，浏览器不拉流，读数又恒为静音。
      monitor = track.clone()
      ctx = sharedMicrophoneMeter()
      if (!ctx) {
        monitor.stop()
        monitor = null
        return
      }
      void ctx.resume()
      source = ctx.createMediaStreamSource(new MediaStream([monitor]))
      analyser = ctx.createAnalyser()
      analyser.fftSize = FFT_SIZE
      analyser.smoothingTimeConstant = 0.5
      buf = new Uint8Array(analyser.fftSize)
      sink = ctx.createGain()
      sink.gain.value = 0
      source.connect(analyser)
      analyser.connect(sink)
      sink.connect(ctx.destination)
      loop()
    } catch {
      monitor?.stop()
      source?.disconnect()
      analyser?.disconnect()
      sink?.disconnect()
      ctx = null
      source = null
      analyser = null
      sink = null
      monitor = null
    }
  }

  function loop() {
    if (!analyser || !buf) return
    raf = requestAnimationFrame(loop)
    const now = performance.now()
    if (readLevel && !levelBusy && now - levelAt > 100) {
      levelBusy = true
      levelAt = now
      readLevel()
        .then((value) => {
          if (Number.isFinite(value)) level = value
        })
        .catch(() => undefined)
        .finally(() => {
          levelBusy = false
        })
    }
    let rms = 0
    try {
      analyser.getByteTimeDomainData(buf as Uint8Array<ArrayBuffer>)
      let sum = 0
      for (let i = 0; i < buf.length; i++) {
        const v = (buf[i] - 128) / 128
        sum += v * v
      }
      rms = Math.sqrt(sum / buf.length)
    } catch {
      rms = 0
    }
    if (rms > RMS_THRESHOLD || level > LEVEL_THRESHOLD) {
      quietSince = now
      setSpeaking(true)
    } else if (speakingSelf.value && now - quietSince > 600) {
      setSpeaking(false)
    }
  }

  function stop() {
    if (raf) cancelAnimationFrame(raf)
    raf = 0
    source?.disconnect()
    analyser?.disconnect()
    sink?.disconnect()
    monitor?.stop()
    source = null
    analyser = null
    sink = null
    monitor = null
    ctx = null
    readLevel = null
    level = 0
    const was = speakingSelf.value
    speakingSelf.value = false
    if (was) onToggle?.(false)
  }

  return { speakingSelf, start, stop }
}
