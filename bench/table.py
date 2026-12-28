#!/usr/bin/env python3
"""The best of each program's runs, side by side: called by run.sh."""
import glob
import os
import sys

best, answers, names = {}, {}, []
for path in sorted(glob.glob(os.path.join(sys.argv[1], "*.*"))):
    program = os.path.basename(path).split(".")[0]
    for line in open(path, encoding="utf-8"):
        name, ns, answer = line.split()
        if name not in names:
            names.append(name)
        key = (name, program)
        best[key] = min(best.get(key, 1 << 62), int(ns))
        answers.setdefault(name, {})[program] = answer

programs = ["binx", "tuned", "go", "rust"]
print(f"{'one takes':22}" + "".join(f"{p:>12}" for p in programs))
for name in names:
    row = [best.get((name, p)) for p in programs]
    print(f"{name:22}" + "".join(f"{'-' if ns is None else f'{ns / 1000:.2f} us':>12}" for ns in row), end="")
    print("   answers differ: " + str(answers[name]) if len(set(answers[name].values())) > 1 else "")
