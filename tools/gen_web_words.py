"""產生 docs/words.js：網頁「英文補完」體驗用的常用字（english_rank.txt 的順序）。

    python tools/gen_web_words.py
"""
import pathlib

root = pathlib.Path(__file__).resolve().parent.parent
words = [w.strip().lower() for w in (root / "english_rank.txt").read_text(encoding="utf-8").splitlines()
         if w.strip() and not w.startswith("#") and w.strip().isalpha()]
out = root / "docs" / "words.js"
out.write_text("// 由 tools/gen_web_words.py 從 english_rank.txt 產生，依常用程度排序\n"
               f'window.RANKED_WORDS = "{" ".join(words)}".split(" ");\n', encoding="utf-8")
print(out, len(words), "words", out.stat().st_size // 1024, "KB")
