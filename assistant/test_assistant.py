import base64
import hashlib
import io
import os
import sqlite3
import subprocess
import tempfile
import unittest
import zipfile
import time
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from unittest.mock import patch
from service import App, Problem
from speech import DEFAULT_TERMS, align, is_backchannel
from vault import CloudCapture, watermarked
from server import wait_export
import struct
import threading

import live_speech
from live_speech import LiveSpeech, utterances
from cryptography.exceptions import InvalidTag


class Features(unittest.TestCase):
    def setUp(self):
        t = tempfile.TemporaryDirectory()
        self.addCleanup(t.cleanup)
        self.d = Path(t.name)
        self.business = self.d / "business.db"
        with sqlite3.connect(self.business) as c:
            c.executescript("""create table meeting_appointment(ID integer,TITLE,CREATOR_ID,THIRD_PARTY_MEETING_ID,THIRD_PARTY_MEETING_NUMBER,DELETED_AT,STATUS);
            create table meeting_participant(APPOINTMENT_ID,USER_ID,DELETED_AT);create table meeting_attendance(APPOINTMENT_ID,USER_ID,MEETING_ID);
            insert into meeting_appointment values(7,'测试',1,'1234567890','1234567890',null,'running'),(8,'他场',8,'2234567890','2234567890',null,'running');
            insert into meeting_participant values(7,2,null),(7,3,null);
            insert into meeting_attendance values(7,2,'1234567890');""")
        self.app = App(
            dict(
                key=base64.b64encode(os.urandom(32)),
                data=str(self.d / "app"),
                meetings=str(self.business),
                models=os.environ.get("WT_MODELS", "/unused"),
            )
        )
        self.roster = {
            "rooms": {
                "1234567890": {
                    "members": [
                        {
                            "source": "weitong",
                            "subject": "1",
                            "id": "aa",
                            "name": "甲",
                            "host": True,
                        },
                        {
                            "source": "weitong",
                            "subject": "2",
                            "id": "bb",
                            "name": "乙",
                            "host": False,
                        },
                    ],
                    "tracks": [],
                }
            }
        }
        patcher = patch.object(self.app, "activity", return_value=self.roster)
        patcher.start()
        self.addCleanup(patcher.stop)
        self.host = self.user(1)
        self.guest = self.user(2)
        self.invited = self.user(3)

    def user(self, i):
        return self.app.access(7, {"id": i, "name": "测试" + str(i)})

    def test_materials_pre_meeting_bundle_and_isolation(self):
        file = self.app.material(self.host, "议程.pdf", b"only-once")
        self.assertEqual(
            self.app.download(self.invited, file["id"]), ("议程.pdf", b"only-once")
        )
        _, z = self.app.download(self.invited)
        self.assertEqual(zipfile.ZipFile(io.BytesIO(z)).read("议程.pdf"), b"only-once")
        self.assertEqual(self.app.state(self.host)["materials"][0]["downloads"], 1)
        with self.assertRaises(Problem):
            self.app.material(self.guest, "other", b"x")
        with self.assertRaises(Problem):
            self.app.access(8, {"id": 1, "name": "A"})
        with self.assertRaises(Problem):
            self.app.material(self.host, "../escape", b"x")
        with self.app.db() as c:
            self.assertNotIn(
                b"only-once", c.execute("select data from materials").fetchone()[0]
            )

    def test_glossary_and_edit_conflict(self):
        self.assertEqual(
            align(
                "卡卫星通信，边云协调 / 洛拉微调 升腾芯片 D C U 水电栈 船舶CCPD",
                DEFAULT_TERMS,
            ),
            "Ka 卫星通信，边云协同 / LoRA微调 昇腾芯片 DCU 水电站 船舶 CCPD",
        )
        self.assertTrue(is_backchannel("是的"))
        self.assertTrue(is_backchannel("嗯，是的。是的"))
        self.assertTrue(is_backchannel("对对对"))
        self.assertTrue(is_backchannel("yeah"))
        self.assertTrue(is_backchannel("Yeah, ok"))
        self.assertTrue(is_backchannel("嗯 yeah"))
        self.assertFalse(is_backchannel("是的，会议推迟到三点"))
        self.assertFalse(is_backchannel("好看"))
        self.assertFalse(is_backchannel("yeah we should ship today"))
        self.app.save_terms(self.host, {"terms": "标准词,别名\n雷达,雷达儿|蕾达"})
        self.assertEqual(self.app.state(self.host)["terms"]["雷达"], ["雷达儿", "蕾达"])
        with self.app.db() as c:
            c.execute(
                "insert into captions(meeting,text,speaker,at) values(7,'我负责周五提交','乙',1000)"
            )
        with self.assertRaises(Problem):
            self.app.minutes(self.host, {"generate": True})
        with self.app.db() as c:
            c.execute("insert into pending_minutes values(7,'测试')")
        self.app.finish_minutes()
        self.assertEqual(self.app.state(self.host)["minutesStatus"], "processing")
        self.assertIsNone(self.app.state(self.host)["minutes"])
        with sqlite3.connect(self.business) as c:
            c.execute("update meeting_appointment set STATUS='ended' where ID=7")
        self.host = self.user(1)
        self.app.finish_minutes()
        out = self.app.state(self.host)["minutes"]
        self.assertIn("行动项", out["body"])
        self.assertIn("乙", out["body"])
        self.assertIn("#1", out["body"])
        self.assertIn("[待办] 责任人：乙；事项：我负责周五提交；时限：周五", out["body"])
        with self.assertRaises(Problem):
            self.app.minutes(self.host, {"revision": 0, "body": "覆盖"})
        self.assertIsNone(self.app.state(self.invited)["minutes"])
        self.assertEqual(
            self.app.minutes(self.host, {"revision": 1, "body": "修订稿"})["revision"],
            2,
        )

    def test_capture_access_consent_and_granular_watermark(self):
        with self.assertRaises(Problem):
            self.app.capture(self.host, {"audience": "attendees"})
        job = self.app.capture(self.host, {})
        self.assertEqual(self.app.state(self.guest)["consent"], [])
        self.assertEqual(
            set(self.app.state(self.host)["consent"]),
            {"microphone", "screen", "camera"},
        )
        fid = "1" * 32
        self.app.consent(self.guest, {"captureId": job["id"], "kinds": ["microphone"]})
        self.assertEqual(self.app.state(self.guest)["consent"], ["microphone"])
        video = subprocess.check_output(
            [
                "/usr/bin/ffmpeg",
                "-loglevel",
                "error",
                "-f",
                "lavfi",
                "-i",
                "color=black:s=480x160:r=10:d=1",
                "-c:v",
                "libx264",
                "-threads",
                "1",
                "-f",
                "matroska",
                "pipe:1",
            ]
        )
        self.app.vault.write_stream(fid, 7, io.BytesIO(video), 1000000)
        with self.app.db() as c:
            c.execute(
                "insert into files values(?,7,?,2,'camera','ready',1,?)",
                (fid, job["id"], len(video)),
            )
        with self.assertRaises(Problem):
            self.app.recording(self.invited, fid)
        with self.assertRaises(Problem):
            self.app.recording(self.guest, fid)
        with self.assertRaises(Problem):
            self.app.share(self.host, job["id"], [2])
        self.app.capture(self.host, {}, True)
        with self.assertRaises(Problem):
            self.app.share(self.guest, job["id"], [2])
        self.app.share(self.host, job["id"], [2])
        digests = []
        for a in (self.host, self.guest):
            row, audit = self.app.recording(a, fid)
            with tempfile.TemporaryFile() as clear:
                self.app.vault.decrypt_to(fid, 7, clear)
                self.assertEqual(
                    hashlib.sha256(clear.read()).digest(),
                    hashlib.sha256(video).digest(),
                )
                clear.seek(0)
                proc = watermarked(clear, "camera", 7, a["uid"], fid, audit)
                output, _ = proc.communicate(timeout=15)
                self.assertEqual(proc.returncode, 0)
            raw = subprocess.check_output(
                [
                    "/usr/bin/ffmpeg",
                    "-loglevel",
                    "error",
                    "-i",
                    "pipe:0",
                    "-vframes",
                    "1",
                    "-threads",
                    "1",
                    "-f",
                    "rawvideo",
                    "-pix_fmt",
                    "gray",
                    "pipe:1",
                ],
                input=output,
            )
            digests.append(hashlib.sha256(raw).digest())
        self.assertNotEqual(*digests)
        path = self.app.vault.dir / (fid + ".enc")
        blob = path.read_bytes()
        self.assertNotIn(video[0:26], blob)
        path.write_bytes(blob[:-20])
        with self.assertRaises((ValueError, InvalidTag)):
            self.app.vault.decrypt_to(fid, 7, io.BytesIO())
        self.app.share(self.host, job["id"], [])
        with self.assertRaises(Problem):
            self.app.recording(self.guest, fid)
        self.app.capture(self.host, {})
        self.assertEqual(self.app.state(self.guest)["consent"], [])
        with self.assertRaises(Problem):
            self.app.consent(self.guest, {"captureId": job["id"], "kinds": ["screen"]})

    def test_repeated_capture_with_delayed_start_and_stop(self):
        start = lambda fid, prev: self.app.capture(
            self.host, {"captureId": fid, "previousCaptureId": prev}
        )
        stop = lambda fid: self.app.capture(self.host, {"captureId": fid}, True)
        first, second, stale = "1" * 32, "2" * 32, "3" * 32
        with ThreadPoolExecutor(4) as pool:
            for result in pool.map(lambda _: start(first, None), range(4)):
                self.assertEqual(result, {"id": first, "running": True})
        self.app.consent(self.guest, {"captureId": first, "kinds": ["camera"]})
        stop(first)
        start(second, first)
        self.assertEqual(stop(first), {"id": first, "running": False})
        self.assertFalse(start(first, None)["running"])
        self.assertEqual(self.app.state(self.guest)["consent"], [])
        self.assertEqual(self.app.state(self.host)["capture"]["id"], second)
        with self.assertRaises(Problem):
            self.app.capture(self.host, {}, True)
        with self.assertRaises(Problem):
            self.app.capture(self.guest, {"captureId": second}, True)
        stop(second)
        with self.assertRaises(Problem):
            start(stale, None)
        state = self.app.state(self.host)
        self.assertIsNone(state["capture"])
        self.assertEqual(state["lastCaptureId"], second)
        self.assertEqual(
            [r["finishReason"] for r in state["managedCaptures"]], ["host_stop"] * 2
        )

    def test_roster_loss_empty_timeout_and_meeting_end(self):
        worker = CloudCapture(self.app)
        first = self.app.capture(self.host, {})["id"]
        worker.empty_since[first] = time.monotonic() - 301
        worker.tick()
        self.assertNotIn(first, worker.empty_since)
        with patch.object(self.app, "activity", side_effect=Problem(503, "offline")):
            with self.assertRaises(Problem):
                self.user(1)
            offline = self.app.access(
                7, {"id": 1, "name": "甲"}, allow_offline_stop=True
            )
            self.assertFalse(offline["member"])
        self.roster["rooms"].clear()
        worker.tick()
        self.assertEqual(self.app.state(self.host)["capture"]["id"], first)
        worker.empty_since[first] -= 301
        worker.tick()
        self.assertEqual(
            self.app.state(self.host)["managedCaptures"][0]["finishReason"],
            "empty_timeout",
        )
        second = self.app.capture(self.host, {})["id"]
        with sqlite3.connect(self.business) as c:
            c.execute("update meeting_appointment set status='ended' where id=7")
        worker.tick()
        self.assertEqual(
            self.app.state(self.host)["managedCaptures"][0]["finishReason"],
            "meeting_ended",
        )
        self.assertFalse(
            self.app.capture(self.host, {"captureId": second}, True)["running"]
        )

    def test_restart_recovers_authenticated_draft_and_current_capture(self):
        fid, cid = "a" * 32, self.app.capture(self.host, {})["id"]
        video = subprocess.check_output(
            [
                "/usr/bin/ffmpeg",
                "-v",
                "error",
                "-f",
                "lavfi",
                "-i",
                "testsrc2=size=96x64:rate=8",
                "-t",
                "1",
                "-c:v",
                "libx264",
                "-threads",
                "1",
                "-f",
                "matroska",
                "pipe:1",
            ]
        )
        vault = self.app.vault
        vault.write_stream(fid, 7, io.BytesIO(video), 1000000)
        out = vault.dir / (fid + ".enc")
        part = vault.dir / (fid + ".part")
        part.write_bytes(out.read_bytes()[:-10])
        out.unlink()
        with self.app.db() as c:
            c.execute(
                "insert into files values(?,7,?,1,'camera','writing',1,0)", (fid, cid)
            )
        worker = CloudCapture(self.app)
        worker.recover()
        state = self.app.state(self.host)
        self.assertEqual(state["capture"]["id"], cid)
        self.assertEqual(state["files"][0]["status"], "ready")
        self.assertEqual(state["files"][0]["captureId"], cid)
        self.assertEqual(state["files"][0]["bytes"], len(video))
        self.assertFalse(part.exists())
        dst = io.BytesIO()
        vault.decrypt_to(fid, 7, dst)
        self.assertEqual(dst.read(), video)

    def test_export_progress_and_idle_timeout(self):
        def run(src):
            return subprocess.Popen(
                ["/usr/bin/python3", "-u", "-c", src], stderr=subprocess.PIPE
            )

        p = run(
            "import sys,time\nfor i in range(12):\n print('frame='+str(i), file=sys.stderr);time.sleep(.1)"
        )
        self.assertEqual(
            wait_export(p, lambda: True, idle_seconds=0.6, max_seconds=4), 0
        )
        p = run("import time;time.sleep(10)")
        with self.assertRaises(Problem) as exc:
            wait_export(p, lambda: True, idle_seconds=0.1, max_seconds=4)
        self.assertEqual(exc.exception.status, 504)
        self.assertIsNotNone(p.poll())

    def test_captions_follow_all_publishers_not_viewer_microphone(self):
        r = self.roster["rooms"]["1234567890"]
        for i, kind, owner in [
            ("1", "camera", "aa"),
            ("2", "microphone", "aa"),
            ("3", "microphone", "bb"),
        ]:
            r["tracks"].append(
                dict(
                    id=i,
                    kind=kind,
                    participantId=owner,
                    path="fixture/" + i,
                    ready=True,
                )
            )
        worker = LiveSpeech(self.app, None)
        self.assertFalse(worker.wanted())
        self.app.transcription(self.guest, True)
        self.assertEqual({s["uid"] for s in worker.wanted().values()}, {1, 2})
        self.app.transcription(self.host, True)
        self.assertEqual(len(worker.wanted()), 2)
        self.app.transcription(self.host, False)
        self.assertTrue(self.app.state(self.host)["transcription"]["active"])
        self.assertFalse(self.app.state(self.host)["transcription"]["enabled"])
        r["members"] = [r["members"][0]]
        self.assertFalse(worker.wanted())
        with self.assertRaises(Problem):
            self.app.transcription(self.invited, True)
        self.app.personal_terms(1, {"terms": {"词": ["主持人别名"]}})
        self.app.personal_terms(2, {"terms": {"词": ["别场"]}})
        self.assertEqual(self.app.state(self.host)["terms"]["词"], ["主持人别名"])
        self.app.save_terms(self.host, {"terms": {"词": ["本场"]}})
        self.assertEqual(self.app.state(self.host)["terms"]["词"], ["本场"])

    def test_roster_blip_keeps_caption_subscription(self):
        r = self.roster["rooms"]["1234567890"]
        r["tracks"].append(
            dict(id="2", kind="microphone", participantId="bb", path="fixture/2", ready=True)
        )
        worker = LiveSpeech(self.app, None)
        self.app.transcription(self.guest, True)
        self.assertEqual(len(worker.wanted()), 1)
        members = r["members"]
        r["members"] = []
        self.assertFalse(worker.wanted())
        r["members"] = members
        self.assertEqual(len(worker.wanted()), 1, "采样缺一拍不能把字幕订阅删掉")
        self.assertTrue(self.app.state(self.guest)["transcription"]["enabled"])
        r["members"] = []
        clock = time.monotonic()
        with patch.object(live_speech.time, "monotonic", return_value=clock):
            worker.wanted()
        with patch.object(
            live_speech.time, "monotonic", return_value=clock + live_speech.VIEWER_GRACE
        ):
            worker.wanted()
        r["members"] = members
        self.assertFalse(self.app.state(self.guest)["transcription"]["enabled"])

    @unittest.skipUnless(os.environ.get("WT_MODELS"), "speech model fixtures")
    def test_real_speech_voice_binding_translation_and_revoke(self):
        path = Path(os.environ["WT_MODELS"])
        en = (path / "en.wav").read_bytes()
        zh = (path / "zh.wav").read_bytes()
        self.app.bind(self.guest, en)
        first = self.app.caption(self.host, en, "test-chunk-one", "")
        self.assertEqual(first, self.app.caption(self.host, en, "test-chunk-one", ""))
        second = self.app.caption(self.host, zh, "test-chunk-two", "")
        rows = self.app.state(self.host)["captions"]
        self.assertEqual([r["lang"] for r in rows], ["en", "zh"])
        self.assertEqual(rows[0]["attribution"], "voice")
        self.assertEqual(rows[0]["speaker_id"], 2)
        self.assertEqual(rows[1]["attribution"], "microphone")
        self.assertTrue(self.app.translate(self.guest, first["id"], "zh")["text"])
        self.assertTrue(self.app.translate(self.guest, second["id"], "en")["text"])
        self.app.bind(self.guest, None)
        self.assertFalse(self.app.state(self.guest)["voiceBound"])
        self.assertFalse(self.app.state(self.invited)["captions"])


class UtteranceCuts(unittest.TestCase):
    def frame(self, level):
        sample = int(max(-1, min(1, level)) * 32767)
        return struct.pack("<1600h", *([sample] * 1600))

    def read(self, chunks):
        pending = list(chunks)

        class Src:
            def read(self, _n):
                return pending.pop(0) if pending else b""

        return list(utterances(Src()))

    def lengths(self, pieces):
        return [len(p[1]) // 1600 for p in pieces]

    def test_closes_after_a_real_pause_and_trims_the_tail(self):
        pieces = self.read([self.frame(0.05)] * 6 + [self.frame(0)] * 6)
        # 6 帧有声 + 句尾只留 2 帧静音
        self.assertEqual(self.lengths(pieces), [8])

    def test_keeps_pre_roll_so_the_first_word_is_not_clipped(self):
        pieces = self.read([self.frame(0)] * 4 + [self.frame(0.05)] * 10 + [self.frame(0)] * 6)
        # 起头 3 帧气口 + 10 帧有声 + 2 帧句尾
        self.assertEqual(self.lengths(pieces), [15])

    def test_a_short_pause_inside_a_sentence_does_not_cut(self):
        pieces = self.read(
            [self.frame(0.05)] * 8 + [self.frame(0)] * 3 + [self.frame(0.05)] * 8 + [self.frame(0)] * 6
        )
        self.assertEqual(self.lengths(pieces), [8 + 3 + 8 + 2])

    def test_a_long_sentence_is_cut_at_a_clause_pause(self):
        pieces = self.read(
            [self.frame(0.05)] * 32 + [self.frame(0)] * 3 + [self.frame(0.05)] * 5 + [self.frame(0)] * 6
        )
        # 前半句在 300ms 子句停顿处收束（句尾留 2 帧）；后半句带着 3 帧起头气口
        self.assertEqual(self.lengths(pieces), [32 + 2, 3 + 5 + 2])

    def test_hard_cut_falls_back_to_the_quietest_frame_not_mid_word(self):
        frames = [self.frame(0.05)] * 90
        frames[70] = self.frame(0.02)  # 连续说话中最轻的一帧
        pieces = self.read(frames)
        # 80 帧时强制切：回退到最近 1.5s 里最安静的第 70 帧，余下接着算下一段
        self.assertEqual(self.lengths(pieces), [71, 19])

    def test_soft_voice_is_still_picked_up(self):
        pieces = self.read([self.frame(0.007)] * 10 + [self.frame(0)] * 6)
        self.assertEqual(self.lengths(pieces), [12])

    def test_drops_a_short_blip(self):
        self.assertEqual(self.read([self.frame(0.05)] * 2 + [self.frame(0)] * 6), [])


class LiveSpeechPipeline(unittest.TestCase):
    def test_slow_recognition_never_drops_audio(self):
        import io
        import live_speech

        voiced = struct.pack("<1600h", *([1600] * 1600))
        silent = struct.pack("<1600h", *([0] * 1600))
        sentence = voiced * 8 + silent * 6
        audio = sentence * 4

        class Proc:
            stdout = io.BytesIO(audio)

            def poll(self):
                return 0

            def wait(self):
                return 0

            def kill(self):
                pass

        class Media:
            socket_timeout = "-timeout"

            def media_uri(self, path):
                return path

        seen = []

        class App:
            def caption_pcm(self, speaker, pcm, nonce, language, at, wait=2):
                time.sleep(0.2)  # 识别比说话慢：后面的片段会在队列里积压
                seen.append(len(pcm))
                return {"id": 1}

        worker = LiveSpeech(App(), Media())
        with patch.object(live_speech.subprocess, "Popen", return_value=Proc()):
            worker.start(("m", "p", "t", "path"), {"uid": 1})
            _proc, _cancelled, thread = worker.active[("m", "p", "t", "path")]
            thread.join(timeout=10)
        self.assertFalse(thread.is_alive())
        # 首句 8 帧有声 + 2 帧句尾；后三句各多 3 帧起头气口（13 帧）。
        # 积压时允许合并成更少的几段，但总量一帧都不能少
        self.assertEqual(sum(seen), (10 + 13 * 3) * 1600)
        self.assertLessEqual(len(seen), 4)
        self.assertLess(len(seen), 4, "识别慢时积压的片段应被合并解码，而不是逐段排队")

    def test_status_blips_do_not_stop_running_streams(self):
        class Proc:
            def __init__(self):
                self.terminated = False

            def poll(self):
                return 0 if self.terminated else None

            def terminate(self):
                self.terminated = True

        class Alive:
            def is_alive(self):
                return True

        key = ("m", "p", "t", "path")
        speaker = {"uid": 1}
        worker = LiveSpeech(None, None)
        proc = Proc()
        worker.active[key] = (proc, threading.Event(), Alive())
        clock = 1000.0
        with patch.object(live_speech.time, "monotonic", return_value=clock):
            worker.reconcile({})
        self.assertFalse(proc.terminated, "麦克风缺席一拍不能立刻停拉流")
        with patch.object(live_speech.time, "monotonic", return_value=clock + 1):
            worker.reconcile({key: speaker})
        with patch.object(
            live_speech.time, "monotonic", return_value=clock + live_speech.TRACK_GRACE
        ):
            worker.reconcile({})
        self.assertFalse(proc.terminated, "重新出现后缺席计时应清零")
        with patch.object(
            live_speech.time, "monotonic", return_value=clock + 2 * live_speech.TRACK_GRACE + 1
        ):
            worker.reconcile({})
        self.assertTrue(proc.terminated)

        proc = Proc()
        worker = LiveSpeech(None, None)
        worker.active[key] = (proc, threading.Event(), Alive())
        calls = []

        def flaky():
            calls.append(1)
            if len(calls) >= 3:
                worker.stop.set()
            raise RuntimeError("在会状态暂不可用")

        worker.wanted = flaky
        worker.app = type("A", (), {"finish_minutes": lambda self: None})()
        with patch.object(worker.stop, "wait", return_value=None):
            reconciled = []
            original = worker.reconcile
            worker.reconcile = lambda wanted, force=False: reconciled.append(force) or original(
                wanted, force
            )
            worker.run()
        self.assertEqual(reconciled, [True], "状态取不到时不应在中途全停，只在退出时收尾")


if __name__ == "__main__":
    unittest.main()
