"""Transcribe each published meeting microphone once while anyone is watching captions."""

import logging
import queue
import secrets
import subprocess
import threading
import time
from collections import deque

import numpy as np


# 100 ms 一帧。断句原则：句子在「说话人真的停下来」时收束，不在字中间切。
#   · 正常停顿 ≥ END_QUIET 帧：整句收束；
#   · 句子已经够长（≥ SOFT_FRAMES）时，更短的停顿（≥ CLAUSE_QUIET 帧）就算子句边界，及时出字，不让长句拖到最后才一次出来；
#   · 连续说到 HARD_FRAMES 仍没停顿：回退到最近 1.5 s 里**最安静**的那一帧切开，余下的接着算下一段，
#     而不是在当前帧（往往是字中间）硬切。
END_QUIET = 6  # 约 600ms 停顿收束整句（原 500ms 会在思考停顿处断句）
CLAUSE_QUIET = 3  # 长句里约 300ms 的停顿即可作子句边界
SOFT_FRAMES = 30  # 句子长于约 3s 后启用子句边界
HARD_FRAMES = 80  # 最长约 8s 才强制切（原 4.5s）
HARD_WINDOW = 15  # 强制切时在最近约 1.5s 内找最安静的一帧
PRE_ROLL = 3  # 起头前保留约 300ms 静音/气口，避免首字被削掉
TAIL_KEEP = 2  # 句尾静音留约 200ms 给识别器，其余裁掉省算力
MIN_SPOKEN = 5  # 有声帧不足约 500ms 视为噪声碎片
# 能量门限：起声需要高于 ON，已在说话时只要不低于 OFF 就算还在说（滞回，避免字间气口被当成停顿）。
# 另跟踪底噪：安静帧的 RMS 滑动平均，门限随底噪抬高，嘈杂环境不会一直触发。
ON_LEVEL = 0.006
OFF_LEVEL = 0.004
NOISE_ON = 3.0
NOISE_OFF = 2.0
# 识别队列积压时一次最多合并解码的时长（秒）：宁可合并成一段，也不丢字。
MERGE_SECONDS = 12
# 在会状态是采样出来的，媒体服务忙（例如有人共享屏幕）时会短暂取不到或缺几项。
# 这些抖动不能当成「人走了 / 麦关了」：拉流在缺席满 TRACK_GRACE 秒后才停，
# 字幕订阅在缺席满 VIEWER_GRACE 秒后才删，整个在会状态取不到满 OUTAGE_GRACE 秒才全停。
TRACK_GRACE = 10
VIEWER_GRACE = 60
OUTAGE_GRACE = 30
# 后台转录等识别名额的上限（秒）。网页请求只等 2 秒，后台不必和它抢着失败。
CAPTION_WAIT = 30


def utterances(source):
    preroll = deque(maxlen=PRE_ROLL)
    frames = []
    levels = []
    spoken = quiet = 0
    started = 0.0
    floor = 0.0

    def reset(keep=0):
        nonlocal frames, levels, spoken, quiet
        preroll.clear()
        if keep:
            preroll.extend(frames[-keep:])
        frames, levels, spoken, quiet = [], [], 0, 0

    while True:
        data = source.read(3200)  # 100 ms, 16 kHz PCM16 mono
        if not data:
            if spoken >= MIN_SPOKEN and frames:
                yield started, np.concatenate(frames)
            return
        frame = np.frombuffer(data[: len(data) // 2 * 2], dtype="<i2").astype(np.float32) / 32768
        if not frame.size:
            continue
        level = float(np.sqrt(np.mean(frame * frame)))
        in_speech = bool(frames)
        threshold = (
            max(OFF_LEVEL, floor * NOISE_OFF) if in_speech else max(ON_LEVEL, floor * NOISE_ON)
        )
        audible = level > threshold
        if not audible and level < ON_LEVEL:
            floor = level if floor == 0 else floor * 0.95 + level * 0.05
        if not in_speech:
            if not audible:
                preroll.append(frame)
                continue
            started = time.time() - (len(preroll) + 1) * len(frame) / 16000
            frames = list(preroll)
            levels = [0.0] * len(frames)
            preroll.clear()
        frames.append(frame)
        levels.append(level)
        spoken += int(audible)
        quiet = 0 if audible else quiet + 1

        if quiet >= END_QUIET or (len(frames) >= SOFT_FRAMES and quiet >= CLAUSE_QUIET):
            end = len(frames) - max(0, quiet - TAIL_KEEP)
            if spoken >= MIN_SPOKEN:
                yield started, np.concatenate(frames[:end])
            reset(keep=PRE_ROLL if quiet else 0)
        elif len(frames) >= HARD_FRAMES:
            # 一直没停顿：在最近一小段里挑最安静的帧切开，余下的作为下一段的开头。
            lo = len(frames) - HARD_WINDOW
            cut = lo + int(np.argmin(levels[lo:]))
            head, tail = frames[: cut + 1], frames[cut + 1 :]
            tail_levels = levels[cut + 1 :]
            if spoken >= MIN_SPOKEN:
                yield started, np.concatenate(head)
            started += len(head) * len(frame) / 16000
            frames, levels = tail, tail_levels
            spoken = sum(1 for lv in tail_levels if lv > OFF_LEVEL)
            quiet = 0
            preroll.clear()


class LiveSpeech:
    def __init__(self, app, media):
        self.app = app
        self.media = media
        self.active = {}
        self.retry = {}
        self.missing = {}
        self.absent = {}
        self.stop = threading.Event()

    def wanted(self):
        with self.app.db() as c:
            viewers = c.execute("select * from caption_viewers").fetchall()
        rooms = self.app.activity()["rooms"] if viewers else {}
        meetings = {}
        now = time.monotonic()
        seen = set()
        with self.app.db() as c:
            for v in viewers:
                room = rooms.get(v["number"], {})
                people = {m["id"]: m for m in room.get("members", []) if m["source"] == "weitong"}
                person = people.get(v["member"])
                who = (v["meeting"], v["member"], v["uid"])
                if not person or str(person["subject"]) != str(v["uid"]):
                    if now - self.absent.setdefault(who, now) >= VIEWER_GRACE:
                        c.execute(
                            "delete from caption_viewers where meeting=? and member=? and uid=?",
                            who,
                        )
                        self.absent.pop(who, None)
                    continue
                seen.add(who)
                meetings[v["meeting"]] = (v, people, room)
        for who in list(self.absent):
            if who in seen:
                del self.absent[who]
        wanted = {}
        for mid, (v, people, room) in meetings.items():
            for track in room.get("tracks", []):
                person = people.get(track["participantId"])
                if track["kind"] != "microphone" or not track["ready"] or not person:
                    continue
                key = (mid, person["id"], track["id"], track["path"])
                wanted[key] = dict(
                    id=mid,
                    uid=int(person["subject"]),
                    name=person["name"],
                    member=person,
                    title=v["title"],
                )
        return wanted

    def start(self, key, speaker):
        proc = subprocess.Popen(
            [
                "/usr/bin/ffmpeg",
                "-nostdin",
                "-loglevel",
                "error",
                "-rtsp_transport",
                "tcp",
                self.media.socket_timeout,
                "8000000",
                "-fflags",
                "nobuffer",
                "-flags",
                "low_delay",
                "-analyzeduration",
                "200000",
                "-probesize",
                "32768",
                "-i",
                self.media.media_uri(key[3]),
                "-map",
                "0:a:0",
                "-vn",
                "-ac",
                "1",
                "-ar",
                "16000",
                "-f",
                "s16le",
                "pipe:1",
            ],
            stdin=subprocess.DEVNULL,
            stdout=subprocess.PIPE,
            stderr=subprocess.DEVNULL,
        )
        cancelled = threading.Event()
        # 读音频和识别必须分线程：识别一段要几百毫秒，期间若不读管道，ffmpeg 写满管道就会卡住，
        # 积压的音频要么整体延后、要么被丢，表现就是「速度跟不上、丢字」。
        jobs = queue.Queue()

        def recognize():
            while True:
                item = jobs.get()
                if item is None:
                    return
                batch = [item]
                finished = False
                # 识别跟不上时，把已经排队的片段并成一段一起解：不丢字，也让积压一次追平。
                while sum(len(p) for _, p in batch) < 16000 * MERGE_SECONDS:
                    try:
                        nxt = jobs.get_nowait()
                    except queue.Empty:
                        break
                    if nxt is None:
                        finished = True
                        break
                    batch.append(nxt)
                if not cancelled.is_set():
                    at = batch[0][0]
                    pcm = batch[0][1] if len(batch) == 1 else np.concatenate([p for _, p in batch])
                    try:
                        self.app.caption_pcm(
                            speaker, pcm, secrets.token_hex(16), "auto", at, wait=CAPTION_WAIT
                        )
                    except Exception:
                        # 一段失败不能带着后面的话一起停。
                        logging.exception("Meeting caption segment failed")
                if finished:
                    return

        worker = threading.Thread(target=recognize, daemon=True)

        def consume():
            worker.start()
            try:
                with proc.stdout as reader:
                    for at, pcm in utterances(reader):
                        if cancelled.is_set():
                            break
                        jobs.put((at, pcm))
            except Exception:
                logging.exception("Meeting microphone transcription stopped")
            finally:
                if proc.poll() is None:
                    proc.kill()
                proc.wait()
                jobs.put(None)
                worker.join(timeout=30)

        thread = threading.Thread(target=consume, daemon=True)
        self.active[key] = (proc, cancelled, thread)
        thread.start()

    def reconcile(self, wanted, force=False):
        now = time.monotonic()
        for key, (proc, cancelled, thread) in list(self.active.items()):
            if key in wanted:
                self.missing.pop(key, None)
            elif force or now - self.missing.setdefault(key, now) >= TRACK_GRACE:
                cancelled.set()
                if proc.poll() is None:
                    proc.terminate()
            if not thread.is_alive():
                del self.active[key]
                self.missing.pop(key, None)
                self.retry[key] = now + 3
        self.retry = {k: at for k, at in self.retry.items() if k in wanted and at > now}
        for key, speaker in wanted.items():
            if key not in self.active and key not in self.retry:
                self.start(key, speaker)

    def run(self):
        next_minutes = 0
        outage = 0.0
        try:
            while not self.stop.is_set():
                try:
                    wanted = self.wanted()
                except Exception:
                    # 取不到在会状态时保持现有拉流：以前这里直接全停，状态采样一抖，
                    # 所有人的转录就断一次、正说着的那句也跟着丢。
                    now = time.monotonic()
                    if not outage:
                        outage = now
                        logging.exception("Meeting microphone status unavailable")
                    if now - outage >= OUTAGE_GRACE:
                        self.reconcile({}, force=True)
                else:
                    if outage:
                        logging.info("Meeting microphone status recovered")
                    outage = 0.0
                    self.reconcile(wanted)
                if time.monotonic() >= next_minutes:
                    try:
                        self.app.finish_minutes()
                    except Exception:
                        logging.exception("Meeting minutes will be retried")
                    next_minutes = time.monotonic() + 5
                self.stop.wait(1)
        finally:
            self.reconcile({}, force=True)
