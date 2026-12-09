import collections
import os
import re
import sys

log, root = sys.argv[1], sys.argv[2]
goroot = sys.argv[3]
line = re.compile(r'^(\d+) +(\w+)\((.*)\) += (-?\d+|\?)')
exe = {}
rows = collections.Counter()
per_exe = collections.Counter()
for raw in open(log):
    m = line.match(raw)
    if not m:
        continue
    pid, call, args, ret = m.group(1), m.group(2), m.group(3), m.group(4)
    if call in ('execve', 'execveat') and ret == '0':
        exe[pid] = os.path.basename(re.search(r'"([^"]*)"', args).group(1))
    who = exe.get(pid, '?')
    strs = re.findall(r'"((?:[^"\\]|\\.)*)"', args)
    path = strs[0] if strs else None
    flags = args
    if call in ('openat', 'open') and 'O_WRONLY' in flags:
        kind = 'write-only open (flag)'
    elif path == '' and 'AT_EMPTY_PATH' in flags:
        kind = 'empty path + AT_EMPTY_PATH (flag)'
    elif path is None:
        kind = 'no path decoded'
    elif not path.startswith('/'):
        kind = 'relative path'
    elif path == root or path.startswith(root + '/'):
        kind = 'under the root (kept)'
    elif path.startswith(goroot):
        kind = 'GOROOT (path only)'
    elif path.startswith(('/proc', '/sys', '/dev')):
        kind = '/proc /sys /dev (path only)'
    elif path.startswith(('/usr', '/lib', '/etc', '/bin')):
        kind = 'system (path only)'
    else:
        kind = 'other absolute (path only)'
    rows[kind] += 1
    per_exe[(who, call)] += 1
total = sum(rows.values())
print(f'| class | calls | share |')
print('| --- | --- | --- |')
for k, n in rows.most_common():
    print(f'| {k} | {n} | {100 * n / total:.1f}% |')
print(f'| total | {total} | |')
print()
print('| process image | call | calls |')
print('| --- | --- | --- |')
for (who, call), n in per_exe.most_common(25):
    print(f'| {who} | {call} | {n} |')
