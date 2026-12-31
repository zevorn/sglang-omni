import datetime
import json
import os
import shutil
import sqlite3
import time
import uuid

typeless_db = os.path.expanduser("~/Library/Application Support/Typeless/typeless.db")
voxt_db = os.path.expanduser("~/Library/Application Support/VoxtNew/voxtnew.db")
repo_root = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))
backup_dir = os.path.join(repo_root, ".local-verify")
os.makedirs(backup_dir, exist_ok=True)

if not os.path.exists(typeless_db):
    raise FileNotFoundError(f"Typeless database not found: {typeless_db}")
if not os.path.exists(voxt_db):
    raise FileNotFoundError(f"Voxt database not found: {voxt_db}")

ts = time.strftime("%Y%m%d-%H%M%S")
for suffix in ("", "-wal", "-shm"):
    src = voxt_db + suffix
    if os.path.exists(src):
        shutil.copy2(src, os.path.join(backup_dir, f"voxtnew.db.pre-typeless-import-{ts}{suffix}"))


def parse_iso_ms(value):
    if not value:
        return int(time.time() * 1000)
    dt = datetime.datetime.fromisoformat(value.replace("Z", "+00:00"))
    if dt.tzinfo is None:
        dt = dt.replace(tzinfo=datetime.timezone.utc)
    return int(dt.timestamp() * 1000)


def decode_json_blob(raw):
    if not raw:
        return {}
    if isinstance(raw, bytes):
        raw = raw.decode("utf-8", errors="ignore")
    try:
        parsed = json.loads(raw)
        return parsed if isinstance(parsed, dict) else {}
    except Exception:
        return {}


src_conn = sqlite3.connect(f"file:{typeless_db}?mode=ro", uri=True)
dst_conn = sqlite3.connect(voxt_db)
dst_cur = dst_conn.cursor()

rows = src_conn.execute(
    """
    SELECT id, mode, refined_text, duration, created_at, mode_meta
    FROM history_v2
    WHERE status = 'completed'
      AND refined_text IS NOT NULL
      AND trim(refined_text) != ''
    ORDER BY created_at ASC
    """
).fetchall()

kind_map = {
    "voice_transcript": "transcribe",
    "voice_translation": "translate",
    "voice_command": "rewrite",
}

inserted = 0
skipped = 0
by_kind = {"transcribe": 0, "translate": 0, "rewrite": 0}
daily_delta = {}

for rid, mode, refined_text, duration, created_at, mode_meta in rows:
    kind = kind_map.get(mode, "transcribe")
    voxt_id = f"typeless:{rid}"
    created_ms = parse_iso_ms(created_at)
    audio_ms = int(round(duration * 1000)) if isinstance(duration, (int, float)) and duration > 0 else 0
    meta = decode_json_blob(mode_meta)
    target_lang = str(meta.get("output_language") or "") if kind == "translate" else ""
    ai_result = meta.get("ai_result") if isinstance(meta.get("ai_result"), dict) else {}
    prompt_text = str(ai_result.get("user_prompt") or "") if kind == "rewrite" else ""
    result_text = refined_text.strip()
    raw_text = prompt_text.strip() if prompt_text.strip() else result_text

    dst_cur.execute(
        """
        INSERT OR IGNORE INTO history (
            id, kind, created_at, status, error,
            app_bundle, app_name, url_host, rule_id, rule_name,
            raw_text, source_text, prompt_text, result, target_lang,
            delivery, asr_provider, asr_model, llm_provider, llm_model,
            audio_ms, asr_ms, llm_ms, total_ms, audio
        ) VALUES (
            ?, ?, ?, 'done', '',
            '', 'Typeless', '', '', '',
            ?, '', ?, ?, ?,
            'imported', 'typeless', 'Typeless', '', '',
            ?, 0, 0, 0, ''
        )
        """,
        (
            voxt_id,
            kind,
            created_ms,
            raw_text,
            prompt_text,
            result_text,
            target_lang,
            audio_ms,
        ),
    )
    if dst_cur.rowcount == 1:
        inserted += 1
        by_kind[kind] += 1
        local_day = datetime.datetime.fromtimestamp(created_ms / 1000.0).strftime("%Y-%m-%d")
        bucket = daily_delta.setdefault(local_day, {"count": 0, "chars": 0, "spoken": 0, "audio_ms": 0})
        char_len = len(result_text)
        bucket["count"] += 1
        bucket["chars"] += char_len
        bucket["spoken"] += len(raw_text)
        bucket["audio_ms"] += audio_ms
    else:
        skipped += 1

now_ms = int(time.time() * 1000)

# Merge newly inserted daily activity into activity:days without double-counting.
if daily_delta:
    act_row = dst_cur.execute("SELECT doc FROM documents WHERE key = 'activity:days'").fetchone()
    act_doc = json.loads(act_row[0]) if act_row else {"days": {}}
    days = act_doc.setdefault("days", {})
    for day, delta in daily_delta.items():
        cur_day = days.setdefault(day, {"count": 0, "chars": 0, "spoken": 0, "audio_ms": 0})
        cur_day["count"] += delta["count"]
        cur_day["chars"] += delta["chars"]
        cur_day["spoken"] += delta["spoken"]
        cur_day["audio_ms"] += delta["audio_ms"]
    dst_cur.execute(
        "INSERT INTO documents (key, doc, updated_at) VALUES ('activity:days', ?, ?) "
        "ON CONFLICT(key) DO UPDATE SET doc = excluded.doc, updated_at = excluded.updated_at",
        (json.dumps(act_doc, ensure_ascii=False), now_ms),
    )

# Ensure history is kept forever so imported older records are never pruned,
# and enable Typeless-style automatic learning from manual edits.
set_row = dst_cur.execute("SELECT doc FROM documents WHERE key = 'settings:app'").fetchone()
if set_row:
    settings = json.loads(set_row[0])
    history_cfg = settings.setdefault("history", {})
    history_cfg["cleanupOff"] = True
    dict_cfg = settings.setdefault("dictionary", {})
    dict_cfg["enabled"] = True
    dict_cfg["learn"] = True
    dict_cfg["autoLearnAll"] = True
    dst_cur.execute(
        "UPDATE documents SET doc = ?, updated_at = ? WHERE key = 'settings:app'",
        (json.dumps(settings, ensure_ascii=False), now_ms),
    )

# Promote any pending edit suggestions into the active dictionary profile.
promoted = 0
sug_row = dst_cur.execute("SELECT doc FROM documents WHERE key = 'dict:suggestions'").fetchone()
prof_row = dst_cur.execute("SELECT id FROM dictionary_profiles WHERE active = 1 LIMIT 1").fetchone()
if sug_row and prof_row:
    profile_id = prof_row[0]
    sug_doc = json.loads(sug_row[0])
    remaining = []
    for item in sug_doc.get("items", []):
        term = (item.get("term") or "").strip()
        heard = [h.strip() for h in item.get("heard", []) if isinstance(h, str) and h.strip()]
        if not term or not heard:
            remaining.append(item)
            continue
        existing = dst_cur.execute(
            "SELECT id, aliases FROM dictionary_terms WHERE profile_id = ? AND lower(term) = lower(?)",
            (profile_id, term),
        ).fetchone()
        if existing:
            tid, aliases_json = existing
            aliases = json.loads(aliases_json or "[]")
            existing_lower = {a.lower() for a in aliases}
            changed = False
            for h in heard:
                if h.lower() != term.lower() and h.lower() not in existing_lower:
                    aliases.append(h)
                    existing_lower.add(h.lower())
                    changed = True
            if changed:
                dst_cur.execute(
                    "UPDATE dictionary_terms SET aliases = ?, updated_at = ? WHERE profile_id = ? AND id = ?",
                    (json.dumps(aliases, ensure_ascii=False), now_ms, profile_id, tid),
                )
                promoted += 1
        else:
            tid = uuid.uuid4().hex
            dst_cur.execute(
                """
                INSERT INTO dictionary_terms (profile_id, id, term, aliases, note, enabled, created_at, updated_at)
                VALUES (?, ?, ?, ?, 'Learned from your fixes. Delete it to undo', 1, ?, ?)
                """,
                (profile_id, tid, term, json.dumps(heard, ensure_ascii=False), now_ms, now_ms),
            )
            promoted += 1
    sug_doc["items"] = remaining
    dst_cur.execute(
        "UPDATE documents SET doc = ?, updated_at = ? WHERE key = 'dict:suggestions'",
        (json.dumps(sug_doc, ensure_ascii=False), now_ms),
    )

dst_conn.commit()
total_history = dst_cur.execute("SELECT count(*) FROM history").fetchone()[0]
total_fts = dst_cur.execute("SELECT count(*) FROM history_fts").fetchone()[0]
total_terms = dst_cur.execute("SELECT count(*) FROM dictionary_terms").fetchone()[0]
dst_conn.close()
src_conn.close()

print(
    json.dumps(
        {
            "typeless_source_rows": len(rows),
            "inserted": inserted,
            "skipped_existing": skipped,
            "by_kind": by_kind,
            "promoted_suggestions": promoted,
            "voxt_total_history": total_history,
            "voxt_total_fts": total_fts,
            "voxt_total_terms": total_terms,
        },
        ensure_ascii=False,
    )
)
