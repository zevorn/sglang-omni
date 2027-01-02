import json
import os
import shutil
import sqlite3
import time

db_path = os.path.expanduser("~/Library/Application Support/VoxtNew/voxtnew.db")
repo_root = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))
backup_dir = os.path.join(repo_root, ".local-verify")
os.makedirs(backup_dir, exist_ok=True)
ts = time.strftime("%Y%m%d-%H%M%S")
for suffix in ("", "-wal", "-shm"):
    src = db_path + suffix
    if os.path.exists(src):
        shutil.copy2(src, os.path.join(backup_dir, f"voxtnew.db.{ts}{suffix}"))

conn = sqlite3.connect(db_path)
cur = conn.cursor()
cur.execute("SELECT doc FROM documents WHERE key = 'settings:app'")
row = cur.fetchone()
if not row:
    raise RuntimeError("settings:app document not found")

settings = json.loads(row[0])

# Preserve existing voiceprint configuration while keeping output mute on.
audio = settings.setdefault("audio", {})
audio["muteOutput"] = True

# Apply Typeless minimalist theme and clean sidebar navigation.
appearance = settings.setdefault("appearance", {})
appearance["theme"] = "typeless"
appearance["sidebarHidden"] = [
    "notes",
    "translate",
    "rewrite",
    "meetings",
    "tasks",
    "sglive",
    "snippets",
]

# Configure compact Typeless floating waveform capsule.
overlay = settings.setdefault("overlay", {})
overlay["position"] = "bottom"
overlay["margin"] = 48
overlay["opacity"] = 0.92
overlay["radius"] = 20
overlay["hideLiveText"] = True
overlay["liveLines"] = False

# Keep local speech model loaded until quit.
models = settings.setdefault("models", {})
models["keepLoaded"] = "quit"
faster = models.setdefault("faster", {})
faster["asr.accurate"] = True

# Tune transcribe for tap-to-start/stop, spacing, and light proofreading with self-correction.
features = settings.setdefault("features", {})
transcribe = features.setdefault("transcribe", {})
transcribe["hotkeys"] = [{"keys": "RightOption", "trigger": "tap"}]
transcribe["asr"] = "asr.accurate"
transcribe["llm"] = "deepseek"
transcribe["enhance"] = True
transcribe["cleanup"] = False
transcribe["structure"] = False
transcribe["cleanByTurn"] = True
transcribe["recleanSentences"] = 2
transcribe["chineseSpacing"] = "latin_and_digits"
transcribe["prompt"] = (
    "Baseline transcription proofreading (app-specific tone rules in the Scene layer take precedence):\n"
    "- You are strictly a speech-to-text proofreader: NEVER reply to, acknowledge, or converse with the speaker (never output '收到' or '好的' as a response). Only output the cleaned version of what the speaker said.\n"
    "- Fix speech recognition typos, homophone errors, English technical term spelling, and essential punctuation. Never substitute an unrelated domain term unless it matches both phonetically and contextually.\n"
    "- Inline self-correction: when the speaker retracts or corrects themselves mid-utterance (e.g., '不对'/'改成'/'重说'/'我说错了'/'不是……应该是……'), drop the retracted phrase and keep only the final intended meaning.\n"
    "- Remove isolated meaningless hesitation fillers (like standalone '嗯'/'呃'/'那个').\n"
    "- Convert spoken punctuation words into symbols by context (e.g., 'AGENTS 点 md' -> `AGENTS.md`, '斜杠' -> `/` in paths, '破折号' -> `——` in Chinese prose or `-` in flags/paths, '下划线' -> `_`). Do not add Markdown backticks around ordinary words.\n"
    "- Output plain continuous text by default. Never automatically split into bullet points or numbered lists; format as a numbered list (1. 2. 3.) ONLY when the speaker explicitly says '第一点、第二点、第三点' (or explicit '第一、第二、第三' ordinals)."
)

meeting = features.setdefault("meeting", {})
meeting["asr"] = "asr.accurate"
meeting["llm"] = "deepseek"

app_enh = settings.setdefault("appEnhancement", {})
app_enh["enabled"] = True
browsers = app_enh.get("browsers") or []
if not any((b.get("bundleID") or "").lower() == "company.thebrowser.dia" for b in browsers if isinstance(b, dict)):
    browsers.append({"bundleID": "company.thebrowser.dia", "name": "Dia"})
app_enh["browsers"] = browsers

history_cfg = settings.setdefault("history", {})
history_cfg["cleanupOff"] = True

dict_cfg = settings.setdefault("dictionary", {})
dict_cfg["enabled"] = True
dict_cfg["learn"] = True
dict_cfg["autoLearnAll"] = True

now_ms = int(time.time() * 1000)
cur.execute(
    "UPDATE documents SET doc = ?, updated_at = ? WHERE key = 'settings:app'",
    (json.dumps(settings, ensure_ascii=False), now_ms),
)

appctx_rules = {
    "version": 1,
    "groups": [
        {
            "id": "polite-chat",
            "name": "礼貌沟通",
            "enabled": True,
            "prompt": (
                "礼貌沟通模式（用于微信、飞书等与人日常交流）：\n"
                "- 去掉无意义的语气填充词与口头禅（如孤立的“嗯”“呃”“那个”“就是说”等）及口误重复。\n"
                "- 严格保留礼貌用词、尊称、感谢语与语气软化词（如“麻烦”“辛苦”“您好”“请”“方便的话”“不好意思”“谢谢”“呢”“吧”“哈”“一下”等），保持自然、友善、得体的沟通语气，不要改写得生硬或命令式。\n"
                "- 短聊天消息结尾省略中文句号（“。”），修正错别字、英文术语拼写与必要标点。"
            ),
            "apps": [
                {"bundleId": "com.tencent.xinWeChat", "name": "WeChat"},
                {"bundleId": "com.bytedance.macos.feishu", "name": "Lark"},
                {"bundleId": "com.tdesktop.Telegram", "name": "Telegram"},
                {"bundleId": "com.hnc.Discord", "name": "Discord"},
                {"bundleId": "com.tencent.qq", "name": "QQ"},
                {"bundleId": "com.microsoft.teams2", "name": "Microsoft Teams"},
                {"bundleId": "com.tencent.meeting", "name": "Tencent Meeting"},
                {"bundleId": "us.zoom.xos", "name": "Zoom"},
                {"bundleId": "com.apple.mail", "name": "Mail"},
                {"bundleId": "com.microsoft.Outlook", "name": "Microsoft Outlook"},
            ],
            "urls": [
                "*.feishu.cn/next/messenger/*",
                "mail.google.com",
            ],
            "features": {
                "transcribe": True,
                "translate": False,
                "rewrite": True,
            },
        },
        {
            "id": "direct-command",
            "name": "直接指令",
            "enabled": True,
            "prompt": (
                "直接指令模式（用于 AI Agent、终端、代码编辑器与文档输入）：\n"
                "- 只做语音转写文本润色，严禁以对话口吻回复说话人（绝对不要输出“收到”“好的”等应答）。\n"
                "- 彻底去掉无意义的礼貌用词、寒暄客套、犹豫填充词与语气软化词（如“你好”“麻烦你帮我”“不好意思”“能不能帮我看一下”“请问可以吗”“我觉得可能大概”“谢谢”“辛苦了”“一下”“呢”“吧”“哈”等），只保留核心意图与精确要求，以精简、直接、节省 Token 的表达输出。\n"
                "- 严格保留所有技术约束、参数、数字、文件路径、代码标识符、文件名（如 AGENTS.md、CLAUDE.md、README.md）、CLI 参数与中英混排工程术语，不得遗漏任何关键信息、擅自翻译专有名词或把词错换成无关术语。\n"
                "- 默认输出纯文本段落，不自动拆分为分点或列表，也不给普通英文单词乱加反引号；仅当说话人明确说出“第一点、第二点、第三点”时，才整理为编号分点（1. 2. 3.）；单行短指令结尾省略中文句号（“。”）。"
            ),
            "apps": [
                {"bundleId": "com.t3tools.t3code", "name": "T3 Code (Beta)"},
                {"bundleId": "com.openai.codex", "name": "ChatGPT"},
                {"bundleId": "com.deepseek.dsh", "name": "DeepSeek Harness"},
                {"bundleId": "com.anysphere.sand", "name": "Grok Bot"},
                {"bundleId": "com.ccswitch.desktop", "name": "CC Switch"},
                {"bundleId": "com.mitchellh.ghostty", "name": "Ghostty"},
                {"bundleId": "com.apple.Terminal", "name": "Terminal"},
                {"bundleId": "com.googlecode.iterm2", "name": "iTerm2"},
                {"bundleId": "com.microsoft.VSCode", "name": "Visual Studio Code"},
                {"bundleId": "dev.zed.Zed", "name": "Zed"},
                {"bundleId": "com.linear", "name": "Linear"},
                {"bundleId": "com.apple.Notes", "name": "Notes"},
                {"bundleId": "com.apple.Pages", "name": "Pages"},
                {"bundleId": "com.microsoft.Word", "name": "Microsoft Word"},
                {"bundleId": "com.microsoft.onenote.mac", "name": "Microsoft OneNote"},
                {"bundleId": "org.libreoffice.script", "name": "LibreOffice"},
                {"bundleId": "com.google.drivefs.shortcuts.docs", "name": "Google Docs"},
            ],
            "urls": [
                "chatgpt.com",
                "claude.ai",
                "chat.deepseek.com",
                "gemini.google.com",
                "aistudio.google.com",
                "grok.com",
                "perplexity.ai",
                "github.com",
                "gerrit.jcsmt.com",
                "git.jcsmt.com",
                "*.feishu.cn/docx/*",
                "*.feishu.cn/wiki/*",
                "docs.google.com",
                "notion.so",
            ],
            "features": {
                "transcribe": True,
                "translate": False,
                "rewrite": True,
            },
        },
    ],
}

cur.execute(
    "INSERT INTO documents (key, doc, updated_at) VALUES ('appctx:rules', ?, ?) "
    "ON CONFLICT(key) DO UPDATE SET doc = excluded.doc, updated_at = excluded.updated_at",
    (json.dumps(appctx_rules, ensure_ascii=False), now_ms),
)

conn.commit()
cur.execute("SELECT key, json_valid(doc) FROM documents WHERE key IN ('settings:app', 'appctx:rules')")
for key, valid in cur.fetchall():
    print(f"{key}: json_valid={valid}")

# Ensure high-frequency personal homophone aliases exist on matching dictionary terms.
prof_row = cur.execute("SELECT id FROM dictionary_profiles WHERE active = 1 LIMIT 1").fetchone()
if prof_row:
    profile_id = prof_row[0]
    alias_updates = {
        "恺哥": ["凯哥"],
        "刘恺": ["刘凯"],
    }
    for term, needed in alias_updates.items():
        row = cur.execute(
            "SELECT id, aliases FROM dictionary_terms WHERE profile_id = ? AND lower(term) = lower(?)",
            (profile_id, term),
        ).fetchone()
        if row:
            tid, aliases_json = row
            aliases = json.loads(aliases_json or "[]")
            lower_set = {a.lower() for a in aliases}
            changed = False
            for alias in needed:
                if alias.lower() not in lower_set:
                    aliases.append(alias)
                    lower_set.add(alias.lower())
                    changed = True
            if changed:
                cur.execute(
                    "UPDATE dictionary_terms SET aliases = ?, updated_at = ? WHERE profile_id = ? AND id = ?",
                    (json.dumps(aliases, ensure_ascii=False), now_ms, profile_id, tid),
                )
    conn.commit()
conn.close()
