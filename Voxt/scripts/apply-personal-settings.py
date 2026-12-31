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
transcribe["structure"] = True
transcribe["cleanByTurn"] = True
transcribe["recleanSentences"] = 2
transcribe["chineseSpacing"] = "latin_and_digits"
transcribe["prompt"] = (
    "Light proofreading with inline self-correction only:\n"
    "- Fix speech recognition typos, homophone errors, English term spelling, and essential punctuation.\n"
    "- Strictly preserve the speaker's personal wording, phrasing habits, sentence order, and natural conversational tone. Do not rewrite into stiff formal prose or paraphrase.\n"
    "- Inline self-correction: when the speaker explicitly retracts or corrects themselves mid-utterance (e.g., '不对'/'改成'/'重说'/'我说错了'/'不是……应该是……'), drop only the retracted earlier phrase and output the final corrected intent cleanly.\n"
    "- Remove only isolated meaningless hesitation fillers (like standalone '嗯'/'呃') while keeping natural conversational expressions.\n"
    "- Convert spoken punctuation words into symbols by context (e.g., 'AGENTS 点 md' -> `AGENTS.md`, '斜杠' -> `/` in paths, '破折号' -> `——` in Chinese prose or `-` in flags/paths, '下划线' -> `_`).\n"
    "- Format as numbered or bulleted lists only when the speaker explicitly enumerates multiple points."
)

meeting = features.setdefault("meeting", {})
meeting["asr"] = "asr.accurate"
meeting["llm"] = "deepseek"

app_enh = settings.setdefault("appEnhancement", {})
app_enh["enabled"] = True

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
            "id": "coding-terminal",
            "name": "Coding & Terminal",
            "enabled": True,
            "prompt": (
                "Developer and coding context: preserve English technical identifiers, filenames (such as AGENTS.md, CLAUDE.md, README.md), "
                "file paths, git branch names, CLI flags, and mixed Chinese-English engineering terms verbatim without translating them. "
                "Omit the trailing Chinese period ('。') on single-line prompts or commands."
            ),
            "apps": [
                {"bundleId": "com.t3tools.t3code", "name": "T3 Code (Beta)"},
                {"bundleId": "com.mitchellh.ghostty", "name": "Ghostty"},
                {"bundleId": "com.microsoft.VSCode", "name": "Visual Studio Code"},
                {"bundleId": "dev.zed.Zed", "name": "Zed"},
                {"bundleId": "com.linear", "name": "Linear"},
                {"bundleId": "com.deepseek.dsh", "name": "DeepSeek Harness"},
            ],
            "urls": [
                "github.com",
                "gerrit.jcsmt.com",
                "git.jcsmt.com",
            ],
            "features": {
                "transcribe": True,
                "translate": False,
                "rewrite": True,
            },
        },
        {
            "id": "im-chat",
            "name": "IM & Chat",
            "enabled": True,
            "prompt": (
                "Instant messaging style: keep natural, direct conversational Chinese tone and concise sentences. "
                "Omit the trailing Chinese period ('。') on short chat messages. Never rewrite into formal email style."
            ),
            "apps": [
                {"bundleId": "com.bytedance.macos.feishu", "name": "Lark"},
                {"bundleId": "com.tencent.xinWeChat", "name": "WeChat"},
                {"bundleId": "com.tdesktop.Telegram", "name": "Telegram"},
                {"bundleId": "com.hnc.Discord", "name": "Discord"},
                {"bundleId": "com.tencent.qq", "name": "QQ"},
                {"bundleId": "com.microsoft.teams2", "name": "Microsoft Teams"},
            ],
            "urls": [
                "*.feishu.cn/next/messenger/*",
            ],
            "features": {
                "transcribe": True,
                "translate": False,
                "rewrite": True,
            },
        },
        {
            "id": "docs-mail",
            "name": "Docs & Mail",
            "enabled": True,
            "prompt": (
                "Document and email writing: use clean standard punctuation and organize multi-point thoughts into clear paragraphs or bullet lists "
                "while keeping the speaker's personal phrasing and tone."
            ),
            "apps": [
                {"bundleId": "com.apple.mail", "name": "Mail"},
                {"bundleId": "com.microsoft.Outlook", "name": "Microsoft Outlook"},
                {"bundleId": "com.apple.Notes", "name": "Notes"},
                {"bundleId": "com.microsoft.Word", "name": "Microsoft Word"},
                {"bundleId": "com.apple.Pages", "name": "Pages"},
            ],
            "urls": [
                "*.feishu.cn/docx/*",
                "*.feishu.cn/wiki/*",
                "docs.google.com",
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
