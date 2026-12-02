import re
from datetime import datetime, timezone, timedelta

ZONE = timezone(timedelta(hours=8))
OWNER_STOP = {
    "建议", "平台", "系统", "报告", "专家", "我们", "项目", "这个", "可以", "需要", "进行",
    "没有", "目前", "整个", "是否", "还是", "以及", "通过", "对于", "关于", "如果", "现在",
    "具体", "相关", "用户", "团队", "会议",
}
DUE_RE = re.compile(
    r"时限[:：]\s*([^；;。]+)|截止(?:到|于)?[^，。；]{0,16}|(?:\d{4}年)?\d{1,2}月\d{1,2}日(?:前|之前)?"
    r"|(?:本|下|这)?周[一二三四五六日天](?:前|之前|内)?|(?:今天|明天|后天|月底|年底|会后)(?:前|之前)?"
    r"|\d+\s*个?\s*(?:工作日|天|周|月)内"
)


def _owner(text, speaker):
    for pattern, group in (
        (r"责任人[:：]\s*([^\s；;，,。]{1,12})", 1),
        (r"由([\u4e00-\u9fa5A-Za-z0-9]{1,8})负责", 1),
        (r"请([\u4e00-\u9fa5]{2,4})(?=负责|跟进|落实|完成|于|在|周|[0-9])", 1),
        (r"([\u4e00-\u9fa5]{2,4})负责", 1),
    ):
        found = re.search(pattern, text)
        if found and found.group(group) not in OWNER_STOP:
            return found.group(group)
    if re.search(r"我(?:来|负责)", text) and speaker and speaker not in OWNER_STOP:
        return speaker
    return "未注明"


def _due(text):
    found = DUE_RE.search(text)
    if not found:
        return "未注明"
    return (found.group(1) or found.group(0)).strip()


def _matter(text):
    sentence = re.sub(r"\s+", " ", text).strip().split("。")[0].strip()
    if len(sentence) > 140:
        return sentence[:140] + "…"
    return sentence


def followup_lines(sections):
    lines = []
    for kind, name in (("决议", "决定"), ("待办", "行动项")):
        for raw in sections[name]:
            matched = re.match(r"^-\s*\[[^\]]+\]\s*(\S+)\s+([\s\S]+)$", raw)
            speaker, text = (matched.group(1), matched.group(2).strip()) if matched else ("", raw)
            matter = _matter(text)
            if len(matter) < 2:
                continue
            lines.append(f"- [{kind}] 责任人：{_owner(text, speaker)}；事项：{matter}；时限：{_due(text)}")
    return lines


def draft(title, rows):
    sections = {"讨论摘要": [], "决定": [], "行动项": [], "待确认": []}
    for r in rows:
        text = r["text"].strip()
        if not text:
            continue
        line = f"- [{datetime.fromtimestamp(r['at'], ZONE):%H:%M:%S} · #{r['id']}] {r['speaker']}　{text}"
        if re.search(
            r"决定|决议|一致同意|确认采用|决定采用|we (?:agreed|decided)|decision", text, re.I
        ):
            target = "决定"
        elif re.search(
            r"负责|截止|提交|跟进|我来|行动项|will (?:send|prepare|deliver)|by (?:Monday|Tuesday|Friday)",
            text,
            re.I,
        ):
            target = "行动项"
        elif re.search(r"[?？]|待确认|待定|尚未|是否|待核实|unresolved|open question", text, re.I):
            target = "待确认"
        else:
            target = "讨论摘要"
        sections[target].append(line)
    parts = ["# " + title, "时间使用北京时间；句子后的来源编号对应会议转录。"]
    for name, lines in sections.items():
        parts.extend(["## " + name, "\n".join(lines) if lines else "暂无对应发言。"])
    tracked = followup_lines(sections)
    parts.extend(["## 会后跟进", "\n".join(tracked) if tracked else "暂无决议或待办。"])
    return "\n\n".join(parts)
