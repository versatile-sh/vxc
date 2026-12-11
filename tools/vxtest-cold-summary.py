import statistics
import sys
from collections import defaultdict

out = sys.argv[1]
rows = defaultdict(list)
for line in open(out + "/times.txt"):
    repo, tag, _, wall, cpu, rss, code = line.split()
    rows[(repo, tag)].append((float(wall), float(cpu), float(rss), int(code)))
print("Module cache: modules are downloaded once per repository before timing, so both tools start with the same warm module cache; build caches are empty for both.")
print()
print("| repo | tool | runs | non-zero exits | median wall s | median cpu s | median rss KiB |")
print("| --- | --- | --- | --- | --- | --- | --- |")
for (repo, tag), v in sorted(rows.items()):
    w, c, m = (statistics.median(x[i] for x in v) for i in range(3))
    bad = sum(1 for x in v if x[3] != 0)
    print(f"| {repo} | {tag} | {len(v)} | {bad} | {w:.1f} | {c:.1f} | {m:.0f} |")
print()
print("```")
print(open(out + "/parity.txt").read())
print("```")
