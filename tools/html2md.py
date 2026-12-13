import re, sys
from html.parser import HTMLParser

class P(HTMLParser):
    def __init__(self):
        super().__init__()
        self.on = self.pre = False
        self.out, self.links = [], []
    def handle_starttag(self, t, a):
        a = dict(a)
        if t == "article" and "day-desc" in (a.get("class") or ""):
            self.on = True; self.out.append("\n\n"); return
        if not self.on: return
        if t in ("p", "ul", "ol"): self.out.append("\n\n")
        elif t == "h2": self.out.append("\n\n## ")
        elif t == "li": self.out.append("\n- ")
        elif t == "pre": self.pre = True; self.out.append("\n\n```\n")
        elif t == "code" and not self.pre: self.out.append("`")
        elif t == "em": self.out.append("*")
        elif t == "a":
            h = a.get("href") or ""
            if h.startswith("/"): h = "https://adventofcode.com" + h
            self.links.append(h); self.out.append("[")
    def handle_endtag(self, t):
        if not self.on: return
        if t == "article": self.on = False
        elif t == "pre": self.pre = False; self.out.append("```\n\n")
        elif t == "code" and not self.pre: self.out.append("`")
        elif t == "em": self.out.append("*")
        elif t == "a": self.out.append("](%s)" % self.links.pop())
    def handle_data(self, d):
        if self.on: self.out.append(d if self.pre else re.sub(r"\s+", " ", d))

p = P(); p.feed(sys.stdin.read())
md = re.sub(r"\n{3,}", "\n\n", re.sub(r"[ \t]+\n", "\n", "".join(p.out))).strip()
if not md: sys.exit("no puzzle text found")
print(md)
