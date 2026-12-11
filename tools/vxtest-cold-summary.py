import statistics
import sys
from collections import defaultdict

out = sys.argv[1]
rows = defaultdict(list)
for line in open(out + "/times.txt"):
    repo, tag, _, wall, cpu, rss = line.split()
    rows[(repo, tag)].append((float(wall), float(cpu), float(rss)))
print("| repo | tool | runs | median wall s | median cpu s | median rss KiB |")
print("| --- | --- | --- | --- | --- | --- |")
for (repo, tag), v in sorted(rows.items()):
    w, c, m = (statistics.median(x[i] for x in v) for i in range(3))
    print(f"| {repo} | {tag} | {len(v)} | {w:.1f} | {c:.1f} | {m:.0f} |")
print()
print("```")
print(open(out + "/parity.txt").read())
print("```")
