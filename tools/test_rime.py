"""Drive the installed rime.dll with the bopomofo_mixed schema in a throwaway
user folder and print candidates / commits for a set of inputs.

usage: python -X utf8 test_rime.py <weasel install dir> <scratch dir>
"""

import ctypes as C
import os
import shutil
import sys

HERE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
SCHEMA = "bopomofo_mixed"


class Traits(C.Structure):
    _fields_ = [("data_size", C.c_int), ("shared_data_dir", C.c_char_p),
                ("user_data_dir", C.c_char_p), ("distribution_name", C.c_char_p),
                ("distribution_code_name", C.c_char_p),
                ("distribution_version", C.c_char_p), ("app_name", C.c_char_p),
                ("modules", C.c_void_p), ("min_log_level", C.c_int),
                ("log_dir", C.c_char_p), ("prebuilt_data_dir", C.c_char_p),
                ("staging_dir", C.c_char_p)]


class Candidate(C.Structure):
    _fields_ = [("text", C.c_char_p), ("comment", C.c_char_p), ("reserved", C.c_void_p)]


class Composition(C.Structure):
    _fields_ = [("length", C.c_int), ("cursor_pos", C.c_int), ("sel_start", C.c_int),
                ("sel_end", C.c_int), ("preedit", C.c_char_p)]


class Menu(C.Structure):
    _fields_ = [("page_size", C.c_int), ("page_no", C.c_int), ("is_last_page", C.c_int),
                ("highlighted_candidate_index", C.c_int), ("num_candidates", C.c_int),
                ("candidates", C.POINTER(Candidate)), ("select_keys", C.c_char_p)]


class Context(C.Structure):
    _fields_ = [("data_size", C.c_int), ("composition", Composition), ("menu", Menu),
                ("commit_text_preview", C.c_char_p), ("select_labels", C.c_void_p)]


class Commit(C.Structure):
    _fields_ = [("data_size", C.c_int), ("text", C.c_char_p)]


SHIFT, CONTROL = 1 << 0, 1 << 2
NAMED = {"Return": 0xFF0D, "Down": 0xFF54, "Escape": 0xFF1B, "space": 0x20, "Tab": 0xFF09,
         "BackSpace": 0xFF08, "Up": 0xFF52}


def setup_user(scratch):
    user = os.path.join(scratch, "user")
    shutil.rmtree(user, ignore_errors=True)
    os.makedirs(os.path.join(user, "lua"))
    for name in ("bopomofo_mixed.schema.yaml", "english_words.txt", "english_rank.txt"):
        shutil.copy(os.path.join(HERE, name), user)
    shutil.copy(os.path.join(HERE, "symkbd", "symkbd.txt"), user)
    for name in os.listdir(os.path.join(HERE, "lua")):
        shutil.copy(os.path.join(HERE, "lua", name), os.path.join(user, "lua"))
    with open(os.path.join(user, "default.custom.yaml"), "w", encoding="utf-8") as f:
        f.write(f"patch:\n  schema_list:\n    - {{schema: {SCHEMA}}}\n")
    return user


def main(install_dir, scratch):
    user = setup_user(scratch)
    logs = os.path.join(scratch, "logs")
    shutil.rmtree(logs, ignore_errors=True)
    os.makedirs(logs)

    rime = C.CDLL(os.path.join(install_dir, "rime.dll"))
    rime.RimeCreateSession.restype = C.c_size_t
    t = Traits()
    t.data_size = C.sizeof(Traits) - C.sizeof(C.c_int)
    t.shared_data_dir = os.path.join(install_dir, "data").encode()
    t.user_data_dir = user.encode()
    t.distribution_name = b"test"
    t.distribution_code_name = b"test"
    t.distribution_version = b"0"
    t.app_name = b"rime.mixed_english_test"
    t.min_log_level = 1
    t.log_dir = logs.encode()
    rime.RimeSetup(C.byref(t))
    rime.RimeInitialize(C.byref(t))
    rime.RimeStartMaintenance(1)
    rime.RimeJoinMaintenanceThread()
    s = C.c_size_t(rime.RimeCreateSession())
    if not rime.RimeSelectSchema(s, SCHEMA.encode()):
        sys.exit("cannot select schema " + SCHEMA)

    def press(item):
        """item: literal key sequence, or (key name / char, modifier mask)."""
        if isinstance(item, str):
            rime.RimeSimulateKeySequence(s, item.encode())
            return
        name, mask = item
        code = NAMED.get(name) or ord(name)
        rime.RimeProcessKey(s, code, mask)

    def state():
        ctx = Context()
        ctx.data_size = C.sizeof(Context) - C.sizeof(C.c_int)
        rime.RimeGetContext(s, C.byref(ctx))
        pre = (ctx.composition.preedit or b"").decode()
        cands = []
        for i in range(ctx.menu.num_candidates):
            c = ctx.menu.candidates[i]
            cands.append(c.text.decode() + ((c.comment or b"").decode()))
        rime.RimeFreeContext(C.byref(ctx))
        cm = Commit()
        cm.data_size = C.sizeof(Commit) - C.sizeof(C.c_int)
        text = None
        if rime.RimeGetCommit(s, C.byref(cm)):
            text = cm.text.decode()
            rime.RimeFreeCommit(C.byref(cm))
        return pre, cands, text

    def run(*items, label=None):
        rime.RimeClearComposition(s)
        press(("Escape", 0))  # also ends English streak
        state()  # drop any pending commit
        for item in items:
            press(item)
        pre, cands, text = state()
        label = label or " ".join(i if isinstance(i, str) else
                                  f"{'S-' if i[1] & SHIFT else ''}{'C-' if i[1] & CONTROL else ''}{i[0]}"
                                  for i in items)
        out = f"{label!r:24} "
        if text is not None:
            out += f"commit={text!r} "
        if pre or cands:
            out += f"[{pre}] " + " | ".join(cands)
        print(out)
        return text

    print("== candidates ==")
    for k in ["400", "2024", "3.14", "hello", "test", "meeting", "so", "we", "mp3", "su3cl3",
              "xjp", "wifi", "thanks",
              # 不在詞表的英文
              "pixpin", "claude", "figma", "notion", "chatgpt",
              # 不打聲調的中文：可以、我們、什麼、為什麼、機會、其實我們可以、我們自己、你們可以、喝水
              "dku", "jiap", "gpak", "jogpak", "rucjo", "fugjiapdku", "jiapyru", "suapdku", "ckgjo"]:
        run(k)

    print("== space commits English ==")
    run("hello", ("space", 0))
    run("pixpin", ("space", 0))
    run("2024", ("space", 0))
    run("su3", ("space", 0))          # 中文排第一：空白鍵照舊是一聲
    run("dku", ("space", 0))
    run("hello", ("Down", 0), ("space", 0))

    print("== Enter / Shift+Enter ==")
    run("hello", ("Return", 0))
    run("su3cl3", ("Return", 0))
    run("su3cl3", ("Return", SHIFT))
    run("su3cl3", ("Return", CONTROL))

    print("== Ctrl / Shift punctuation ==")
    for ch in ",./;'":
        run((ch, CONTROL))
    run(("'", CONTROL), label="C-' again")
    run("su3cl3", (",", CONTROL))
    for ch in "<>?:\"":
        run((ch, SHIFT))
    run("su3cl3", ("?", SHIFT))

    print("== symbol keyboard ==")
    run("`")
    run("`", ("q", 0))
    run("`", ("z", 0))
    run("`", ("`", 0))
    run("`", ("`", 0), ("q", 0))
    run("`", ("`", 0), ("`", 0), ("q", 0))
    run("`", ("`", 0), ("`", 0), ("`", 0), ("q", 0), label="` x4 q (wraps)")
    run("`", ("space", 0))
    run("`", ("Escape", 0))
    run("su3cl3", ("`", 0), ("/", 0))

    print("== completion / Tab ==")
    run("wat")
    run("wat", ("Tab", 0))
    run("wat", ("Tab", 0), ("space", 0))
    run("prog", ("Tab", 0), ("space", 0))
    run("dku", ("Tab", 0))             # 中文：沒有補完，Tab 不處理

    print("== English streak: i want to drink water, ok? ==")
    rime.RimeClearComposition(s)
    state()
    out = []
    for item in ["hello", ("space", 0), "i", ("space", 0), "want", ("space", 0), "to", ("space", 0),
                 "drink", ("space", 0), "wat", ("Tab", 0), (",", 0), ("space", 0), "ok", ("?", SHIFT)]:
        press(item)
        out.append(state()[2] or "")
    print("typed ->", repr("".join(out)))
    pre, cands, _ = state()
    press("a")
    print("streak still on, 'a' ->", state()[:2])
    press(("Return", 0)); state()
    press("ji")
    print("after Enter, 'ji' ->", state()[:2])
    press(("Escape", 0)); state()
    print("streak keeps real Chinese words:")
    run("hello", ("space", 0))
    run("dku")
    print("streak ends on Chinese commit:")
    run("hello", ("space", 0))
    run("su3cl3", ("Return", 0))
    run("ji")
    print("streak + tone keys stays Chinese:")
    run("hello", ("space", 0))
    run("su3cl3")

    print("== ` with the keyboard app running (simulated lock on symkbd.alive) ==")
    k32 = C.windll.kernel32
    k32.CreateFileW.restype = C.c_void_p
    alive = os.path.join(user, "symkbd.alive")
    signal = os.path.join(user, "symkbd.signal")
    h = k32.CreateFileW(alive, 0x40000000, 0, None, 4, 0x80, None)  # GENERIC_WRITE, no sharing
    run("`")
    print("signal file created:", os.path.exists(signal))
    os.remove(signal)
    run("su3cl3", ("`", 0))
    print("signal file created:", os.path.exists(signal))
    k32.CloseHandle(C.c_void_p(h))
    os.remove(signal)
    run("`", label="` (app stopped)")
    print("signal file created:", os.path.exists(signal))

    print("== English mode (ascii_mode) suggestions ==")
    rime.RimeSetOption(s, b"ascii_mode", 1)

    def key_result(*items):
        rime.RimeClearComposition(s)
        state()
        rets = []
        for name, mask in items:
            rets.append(rime.RimeProcessKey(s, NAMED.get(name) or ord(name), mask))
        pre, cands, text = state()
        print(f"{' '.join(n for n, _ in items):24} handled={rets} commit={text!r} [{pre}] " + " | ".join(cands))

    def keys(word):
        return [(c, SHIFT if c.isupper() else 0) for c in word]

    key_result(*keys("hel"))
    key_result(*keys("Hel"))
    key_result(*keys("HEL"))
    key_result(*keys("hel"), ("Tab", 0))
    key_result(*keys("hel"), ("Tab", 0), ("space", 0))
    key_result(*keys("hel"), ("Down", 0), ("Down", 0))
    key_result(*keys("hel"), ("Down", 0), ("Down", 0), ("Return", 0))
    key_result(*keys("hel"), ("Down", 0), ("Up", 0), ("Return", 0))
    key_result(*keys("hello"), (",", 0))
    key_result(*keys("don't"), ("space", 0))
    key_result(*keys("mp3"), ("space", 0))
    key_result(*keys("helx"), ("BackSpace", 0))
    key_result(*keys("hello"), ("Escape", 0))
    key_result(*keys("hello"), ("a", CONTROL))
    key_result(("1", 0), (",", 0), ("space", 0))
    rime.RimeSetOption(s, b"ascii_mode", 0)
    print("Shift in the middle of Chinese -> raw keys stay in composition:")
    RELEASE = 1 << 30
    for word, tail in [("su3cl3", [("Return", 0)]), ("pixpin", [("space", 0)]),
                       ("ru,6", [("Return", 0)]), ("hel", [("Tab", 0), ("Return", 0)])]:
        rime.RimeClearComposition(s); state()
        rime.RimeSimulateKeySequence(s, word.encode())
        rime.RimeProcessKey(s, 0xFFE1, 0)
        h = rime.RimeProcessKey(s, 0xFFE1, RELEASE)
        pre, cands, text = state()
        ascii_on = rime.RimeGetOption(s, b"ascii_mode")
        rets = [rime.RimeProcessKey(s, NAMED.get(n) or ord(n), m) for n, m in tail]
        _, _, text2 = state()
        print(f"   {word:8} shift-release handled={h} ascii={ascii_on} commit={text!r} [{pre}] {' | '.join(cands[:3])}"
              f"  then {[n for n, _ in tail]} handled={rets} commit={text2!r}")
        rime.RimeSetOption(s, b"ascii_mode", 0)
    rime.RimeClearComposition(s); state()
    rime.RimeProcessKey(s, 0xFFE1, 0); rime.RimeProcessKey(s, 0xFFE1, RELEASE)
    print("   Shift with nothing typed toggles ascii_mode:", rime.RimeGetOption(s, b"ascii_mode"))
    rime.RimeSetOption(s, b"ascii_mode", 0)
    print("back to Chinese:")
    run("su3cl3")
    run("hello", ("space", 0))

    print("== learning ==")
    run("so")
    run("so", ("Down", 0), ("Return", 0))
    run("so")
    run("so", ("Down", 0), ("Return", 0))
    run("so")
    rime.RimeFinalize()
    learned = os.path.join(user, "mixed_english_learned.txt")
    if os.path.exists(learned):
        print("learned file:", open(learned, encoding="utf-8").read().splitlines())


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2])
