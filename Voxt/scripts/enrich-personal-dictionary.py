import json
import os
import shutil
import sqlite3
import time
import uuid

voxt_db = os.path.expanduser("~/Library/Application Support/VoxtNew/voxtnew.db")
repo_root = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))
backup_dir = os.path.join(repo_root, ".local-verify")
os.makedirs(backup_dir, exist_ok=True)

ts = time.strftime("%Y%m%d-%H%M%S")
for suffix in ("", "-wal", "-shm"):
    src = voxt_db + suffix
    if os.path.exists(src):
        shutil.copy2(src, os.path.join(backup_dir, f"voxtnew.db.pre-dict-enrich-{ts}{suffix}"))

conn = sqlite3.connect(voxt_db)
cur = conn.cursor()

prof_row = cur.execute("SELECT id FROM dictionary_profiles WHERE active = 1 LIMIT 1").fetchone()
if not prof_row:
    raise RuntimeError("No active dictionary profile found")
profile_id = prof_row[0]
now_ms = int(time.time() * 1000)

# Clean duplicate/typo terms imported from earlier history that conflict with canonical entries.
junk_terms = [
    "Kk 战平台",
    "Cloud Code",
    "ARMM64 EL2",
    "humainze",
    "Humanfia",
    "KeiLC51",
    "Zevisor",
    "uboot",
    "FrameVkernel",
    "virt I/O console",
]
for bad in junk_terms:
    cur.execute(
        "DELETE FROM dictionary_terms WHERE profile_id = ? AND term = ?",
        (profile_id, bad),
    )

# Normalize capitalization of DeepSeek Harness.
cur.execute(
    "UPDATE dictionary_terms SET term = 'DeepSeek Harness', updated_at = ? WHERE profile_id = ? AND term = 'Deepseek Harness'",
    (now_ms, profile_id),
)

# Canonical terms mined from 20,442 real history entries with verified aliases.
# Format: (canonical_term, aliases_to_ensure, note)
curated_terms = [
    # Existing Chinese names & orgs with real homophone aliases
    ("恺哥", ["凯哥"], "Mined from history"),
    ("刘恺", ["刘凯"], "Mined from history"),
    ("陈渝老师", ["陈宇老师"], "Mined from history"),
    ("慕老师", ["穆老师", "木老师"], "Mined from history"),
    ("蒙老师", ["孟老师"], "Mined from history"),
    ("吴伟老师", ["吴威老师"], "Mined from history"),
    ("金伟老师", ["金威老师"], "Mined from history"),
    ("泽文", ["泽闻", "泽纹"], "Mined from history"),
    ("星绽", ["星战"], "Mined from history"),
    ("武所", ["吴所"], "Mined from history"),
    ("洛导", ["罗导"], "Mined from history"),
    ("洛佳", ["罗佳"], "Mined from history"),
    ("振辰", ["振晨", "震辰"], "Mined from history"),
    ("洪全", ["红全", "鸿全"], "Mined from history"),
    ("徐堃元", ["徐坤元"], "Mined from history"),
    ("堃元", ["坤元"], "Mined from history"),
    ("先炳羽", ["先秉羽"], "Mined from history"),
    ("炳羽", ["秉羽"], "Mined from history"),
    ("沐曦", ["木熙", "牧曦"], "Mined from history"),
    ("隼瞻", ["笋瞻", "损瞻"], "Mined from history"),
    ("一苇宇航", ["一伟宇航", "一维宇航"], "Mined from history"),
    ("声纹", ["升温", "声文"], "Mined from history"),
    ("KK对战平台", ["Kk 战平台", "KK 战平台"], "Mined from history"),
    # Existing & new tech terms with real ASR misrecognitions
    ("Voxt", ["Vox", "VoxtNew", "Workext"], "Mined from history"),
    ("Typeless", ["Tablist", "type less"], "Mined from history"),
    ("Gerrit", ["Garrett", "Garret"], "Mined from history"),
    ("Yocto", ["yakto"], "Mined from history"),
    ("RustSBI", ["Rust SBI", "rust-sbi"], "Mined from history"),
    ("OpenSBI", ["Open SBI", "open-sbi"], "Mined from history"),
    ("VirtIO", ["virt io", "virt-io"], "Mined from history"),
    ("ZVisor", ["Z Visor", "z-visor"], "Mined from history"),
    ("MissionHub", ["Mission Hub", "mission-hub"], "Mined from history"),
    ("ProcessMission", ["Process Mission", "process-mission"], "Mined from history"),
    ("DeepSeek Harness", ["deep seek harness"], "Mined from history"),
    ("Keil", [], "ARM / MCS-51 / MCS-251 embedded IDE and compiler toolchain"),
    ("Keil MDK", ["MDK Kill", "MDK kill"], "ARM Microcontroller Development Kit"),
    ("Keil Studio", ["Kill Studio", "MDK Kill Studio"], "ARM Keil Studio IDE"),
    ("Keil C51", ["KeiLC51", "Kill C51"], "Keil C51 compiler for MCS-51"),
    ("MDK", [], "ARM Keil MDK"),
    ("ARM64 EL2", ["ARMM64 EL2"], "Cleaned typo"),
    ("Humanize", ["humainze", "Humanfia"], "Cleaned typo"),
    ("VirtIO console", ["virt I/O console"], "Cleaned casing"),
    ("CLAUDE.md", ["cloud.md", "claude 点 md"], "Mined from history"),
    ("AGENTS.md", ["agents 点 md", "agents 点 d", "a 政", "A 政策 DMD", "agent.md"], "Mined from history"),
    ("rock-5b", ["Rock 5B", "rock5b"], "Mined from history"),
    ("bitbake", ["bit bake", "bit-bake"], "Mined from history"),
    ("U-Boot", ["u boot"], "Mined from history"),
    ("openEuler", ["open euler", "open-euler"], "Mined from history"),
    ("cosim-gpu", ["cosim gpu", "CoSim-GPU", "Cosim-GPU"], "Mined from history"),
    # High-frequency virtualization / OS / embedded terms mined from history
    ("MFCP", [], "Mined from history (223x)"),
    ("DTS", [], "Mined from history (184x)"),
    ("DTB", [], "Mined from history (86x)"),
    ("SoC", [], "Mined from history (163x)"),
    ("RK3588", ["RK 3588", "rk-3588"], "Mined from history (166x)"),
    ("K230", ["K 230"], "Mined from history (111x)"),
    ("RTOS", [], "Mined from history (137x)"),
    ("GDB", [], "Mined from history (132x)"),
    ("vCPU", [], "Mined from history (107x)"),
    ("pCPU", [], "Mined from history (30x)"),
    ("DCO", [], "Mined from history (78x)"),
    ("TCG", [], "Mined from history (75x)"),
    ("ARM64", [], "Mined from history (52x)"),
    ("MCU", [], "Mined from history (49x)"),
    ("MMIO", [], "Mined from history (45x)"),
    ("POSIX", [], "Mined from history (45x)"),
    ("DMA", [], "Mined from history (44x)"),
    ("PCIe", [], "Mined from history (43x)"),
    ("BSP", [], "Mined from history (33x)"),
    ("QML", [], "Mined from history (32x)"),
    ("MMU", [], "Mined from history (30x)"),
    ("NVMe", [], "Mined from history (27x)"),
    ("SMP", [], "Mined from history (25x)"),
    ("Type-1", [], "Mined from history (23x)"),
    ("GTOC", [], "Mined from history (22x)"),
    ("CNB", [], "Mined from history (22x)"),
    ("MCS-251", [], "Mined from history (21x)"),
    ("MCS-51", [], "Mined from history (20x)"),
    ("tdata1", [], "Mined from history (20x)"),
    ("GPGPU", [], "Mined from history (20x)"),
    ("PLCT", [], "Mined from history"),
    ("OSDT", [], "Mined from history"),
    ("OS2ATC", [], "Mined from history"),
    # High-frequency AI / workflow / code filenames mined from history
    ("Agent Harness", [], "Mined from history (58x)"),
    ("T3 Code", [], "Mined from history (16x)"),
    ("GitHub Actions", [], "Mined from history (29x)"),
    ("DeepSeek V4", [], "Mined from history (22x)"),
    ("DeepSeek Flash", [], "Mined from history"),
    ("SGLang", ["sg lang", "sg-lang"], "Mined from history"),
    ("MuJoCo", ["木九口", "木就口", "莫就口", "莫九口", "MojoCo", "mu jo co", "mu-jo-co"], "User requested physics simulator"),
    ("resolve", [], "Solving/closing/parsing: resolve conflict, resolve issue, resolve PR comment, resolve symbol/path"),
    ("reserve", [], "Allocating/keeping: reserve memory, reserved-memory, reserve space/slot"),
    ("Claude Code", [], "Mined from history"),
    ("OpenCode", ["Open Code"], "Mined from history"),
    ("sub-agent", [], "Mined from history (26x)"),
    ("checkpatch.pl", [], "Mined from history"),
    ("west.yml", [], "Mined from history"),
    ("prj.conf", [], "Mined from history"),
    ("zvisor.c", [], "Mined from history"),
]

# Remove conflicting cross-alias "Reserve" from "resolve" if auto-learned earlier.
res_row = cur.execute(
    "SELECT id, aliases FROM dictionary_terms WHERE profile_id = ? AND lower(term) = 'resolve'",
    (profile_id,),
).fetchone()
if res_row:
    rid, r_aliases_json = res_row
    r_aliases = [a for a in json.loads(r_aliases_json or "[]") if a.lower() != "reserve"]
    cur.execute(
        "UPDATE dictionary_terms SET aliases = ?, note = ?, updated_at = ? WHERE profile_id = ? AND id = ?",
        (
            json.dumps(r_aliases, ensure_ascii=False),
            "Solving/closing/parsing: resolve conflict, resolve issue, resolve PR comment, resolve symbol/path",
            now_ms,
            profile_id,
            rid,
        ),
    )

# Keep existing terms so aliases never collide with another canonical term.
all_existing_terms = {
    r[0].lower()
    for r in cur.execute("SELECT term FROM dictionary_terms WHERE profile_id = ?", (profile_id,)).fetchall()
}
for canon, _, _ in curated_terms:
    all_existing_terms.add(canon.lower())

added_terms = 0
updated_aliases = 0

for term, wanted_aliases, note in curated_terms:
    safe_aliases = [
        a for a in wanted_aliases
        if a.lower() != term.lower() and a.lower() not in all_existing_terms
    ]
    row = cur.execute(
        "SELECT id, aliases, note FROM dictionary_terms WHERE profile_id = ? AND lower(term) = lower(?)",
        (profile_id, term),
    ).fetchone()
    if row:
        tid, aliases_json, existing_note = row
        aliases = json.loads(aliases_json or "[]")
        lower_set = {a.lower() for a in aliases}
        changed = False
        for a in safe_aliases:
            if a.lower() not in lower_set:
                aliases.append(a)
                lower_set.add(a.lower())
                changed = True
        if changed:
            cur.execute(
                "UPDATE dictionary_terms SET aliases = ?, updated_at = ? WHERE profile_id = ? AND id = ?",
                (json.dumps(aliases, ensure_ascii=False), now_ms, profile_id, tid),
            )
            updated_aliases += 1
    else:
        tid = uuid.uuid4().hex
        cur.execute(
            """
            INSERT INTO dictionary_terms (profile_id, id, term, aliases, note, enabled, created_at, updated_at)
            VALUES (?, ?, ?, ?, ?, 1, ?, ?)
            """,
            (profile_id, tid, term, json.dumps(safe_aliases, ensure_ascii=False), note, now_ms, now_ms),
        )
        added_terms += 1

# Upgrade personal dictionary Markdown (dictionary.notes) and ASR speechContext.
set_row = cur.execute("SELECT doc FROM documents WHERE key = 'settings:app'").fetchone()
if not set_row:
    raise RuntimeError("settings:app not found")
settings = json.loads(set_row[0])
dict_cfg = settings.setdefault("dictionary", {})
dict_cfg["enabled"] = True
dict_cfg["asrHints"] = True
dict_cfg["glossary"] = True
dict_cfg["learn"] = True
dict_cfg["autoLearnAll"] = True
dict_cfg["speechContext"] = (
    "中英文混说，嵌入式虚拟化与系统软件研发："
    "Zephyr, ZVisor, QEMU, Hypervisor, KVM, U-Boot, Yocto, BitBake, Gerrit, "
    "Keil, Keil MDK, Keil Studio, Keil C51, MCS-51, MCS-251, "
    "RustSBI, OpenSBI, VirtIO, AUTOSAR, openEuler, RK3588, Rock-5B, K230, MFCP, "
    "ProcessMission, MissionHub, DeepSeek Harness, T3 Code, SGLang, MuJoCo, resolve, reserve, AGENTS.md, CLAUDE.md, "
    "Voxt, Typeless, 恺哥, 刘恺, 陈渝老师, 慕老师, 蒙老师, 吴伟老师, 金伟老师, 振辰, 洪全, 星绽, 洛导, 武所, 泽文, 声纹。"
)
dict_cfg["notes"] = (
    "## Speaker Domain Context\n"
    "- Systems, virtualization, embedded Linux, RISC-V/ARM64, and AI agent tooling engineer.\n"
    "- Frequent core terms: `Zephyr`, `ZVisor`, `QEMU`, `Hypervisor`, `KVM`, `U-Boot`, `Yocto`, `BitBake`, "
    "`Keil`, `Keil MDK`, `Keil Studio`, `Keil C51`, `MCS-51`, `MCS-251`, "
    "`Gerrit`, `RustSBI`, `OpenSBI`, `VirtIO`, `AUTOSAR`, `openEuler`, `RK3588`, `Rock-5B`, `K230`, `MFCP`, "
    "`cosim-gpu`, `vCPU`, `pCPU`, `MMIO`, `DTS`, `DTB`, `DCO`, `ProcessMission`, `MissionHub`, "
    "`DeepSeek Harness`, `T3 Code`, `SGLang`, `MuJoCo`, `Voxt`, `Typeless`.\n\n"
    "## Spoken Punctuation & Code Paths\n"
    "- Convert spoken punctuation into symbols by context:\n"
    "  - \"点\" / \"英文点\" -> `.` in filenames, extensions, domains, versions, and identifiers (e.g., \"AGENTS 点 md\" -> `AGENTS.md`, \"zvisor 点 c\" -> `zvisor.c`).\n"
    "  - \"破折号\" -> `——` in Chinese prose, or `-` in CLI flags, filenames, and paths; \"中划线\" / \"短横线\" -> `-`; \"下划线\" -> `_`.\n"
    "  - \"斜杠\" -> `/` in file paths, URLs, and git branch names (e.g., \"src 斜杠 main 点 rs\" -> `src/main.rs`).\n"
    "  - Keep literal Chinese punctuation words only when explicitly discussing the punctuation name itself.\n"
    "- Preserve exact ASCII path syntax without spaces around `/`, `.`, `-`, or `_`. Prefer `path` over homophone `pass` in developer context.\n\n"
    "## High-Risk Homophones & Misrecognitions\n"
    "| Preferred | Common misrecognitions |\n"
    "|---|---|\n"
    "| 恺哥 / 刘恺 | 凯哥 / 刘凯 |\n"
    "| 陈渝老师 | 陈宇老师 |\n"
    "| 吴伟老师 | 吴威老师 |\n"
    "| 金伟老师 | 金威老师 |\n"
    "| 慕老师 / 蒙老师 | 穆老师 / 孟老师 |\n"
    "| 星绽 / 武所 / 洛导 / 泽文 | 星战 / 吴所 / 罗导 / 泽闻 |\n"
    "| 声纹 | 升温, 声文 |\n"
    "| Voxt / Typeless | Workext, Vox, VoxtNew / Tablist, type less |\n"
    "| Gerrit / Yocto | Garrett, Garret / yakto |\n"
    "| CLAUDE.md / AGENTS.md | cloud.md / agent.md, agents 点 md, A 政策 DMD |\n"
    "| ProcessMission / MissionHub | Process Mission / Mission Hub |\n"
    "| RustSBI / VirtIO / ZVisor | Rust SBI / virt io / Z Visor |\n"
    "| MuJoCo | 木九口, 木就口, 莫就口, MojoCo, mu jo co |\n"
    "\n## Contextual Disambiguation (`resolve` vs `reserve` vs `SOL`, `Keil` vs `kill` vs `K230`)\n"
    "- **`resolve`**: use for solving, closing, or parsing (resolve conflict, resolve issue, resolve PR comment, resolve symbol/path/address, 解决/处理/解析).\n"
    "- **`reserve`**: use for pre-allocating, reserving, or keeping (reserve memory, reserved-memory in DTS, reserve space/slot/bandwidth, 预留/保留).\n"
    "- **`SOL`**: AI model codename only (e.g., SOL Ultra, SOL planning); never substitute `Sol` for `resolve` or `reserve`.\n"
    "- **`Keil`** (`Keil MDK`, `Keil Studio`, `Keil C51`): embedded IDE/compiler toolchain (ARM, MCU, MCS-51, MCS-251, MDK); when ASR outputs `kill`, `KAI`, or `keill` in embedded/IDE/MCU/MCS-51/MCS-251/MDK context, correct it to `Keil`. Keep `kill` ONLY for process termination (e.g., kill process/task). Never substitute `K230` for `Keil` or `kill`.\n"
    "- **`K230`**: Canaan RISC-V SoC chip only; never use `K230` unless the speaker actually said K230 / K 230.\n"
)

cur.execute(
    "UPDATE documents SET doc = ?, updated_at = ? WHERE key = 'settings:app'",
    (json.dumps(settings, ensure_ascii=False), now_ms),
)

conn.commit()
total_terms = cur.execute("SELECT count(*) FROM dictionary_terms WHERE profile_id = ?", (profile_id,)).fetchone()[0]
with_aliases = cur.execute("SELECT count(*) FROM dictionary_terms WHERE profile_id = ? AND aliases != '[]'", (profile_id,)).fetchone()[0]
valid = cur.execute("SELECT json_valid(doc) FROM documents WHERE key = 'settings:app'").fetchone()[0]
conn.close()

print(
    json.dumps(
        {
            "added_terms": added_terms,
            "updated_aliases": updated_aliases,
            "total_terms": total_terms,
            "terms_with_aliases": with_aliases,
            "settings_json_valid": valid,
        },
        ensure_ascii=False,
    )
)
