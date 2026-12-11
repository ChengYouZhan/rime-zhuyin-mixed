"""Build english_rank.txt: words of english_words.txt ordered by how common
they are, used by mixed_english.lua for Tab completion.

usage: python gen_rank.py <en_50k.txt> [limit]

en_50k.txt comes from https://github.com/hermitdave/FrequencyWords
(content/2018/en/en_50k.txt, OpenSubtitles 2018, CC BY-SA 4.0).
"""

import os
import re
import sys

HERE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))


def main(freq_path, limit=20000):
    known = set()
    with open(os.path.join(HERE, "english_words.txt"), encoding="utf-8") as f:
        for line in f:
            m = re.match(r"^!?([A-Za-z]+)\s*$", line)
            if m:
                known.add(m.group(1).lower())
    out = []
    with open(freq_path, encoding="utf-8") as f:
        for line in f:
            w = line.split(" ", 1)[0].strip().lower()
            if len(w) >= 2 and w.isascii() and w.isalpha() and w in known and w not in out:
                out.append(w)
                if len(out) >= limit:
                    break
    with open(os.path.join(HERE, "english_rank.txt"), "w", encoding="utf-8", newline="\n") as f:
        f.write("# 注音中英混打：Tab 補完用的常用英文字，越前面越常用。\n")
        f.write("# 排序取自 hermitdave/FrequencyWords（OpenSubtitles 2018，CC BY-SA 4.0），"
                "只保留 english_words.txt 裡有的字。\n")
        f.write("\n".join(out) + "\n")
    print(len(out), "words")


if __name__ == "__main__":
    main(sys.argv[1], *(int(a) for a in sys.argv[2:]))
