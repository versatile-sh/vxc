export type DiffRow = { kind: 'same' | 'add' | 'del' | 'gap'; text: string; before?: number; after?: number };

const context = 3;

function lcs(a: string[], b: string[]): DiffRow[] {
  const n = a.length;
  const m = b.length;
  const width = m + 1;
  const table = new Uint32Array((n + 1) * width);
  for (let i = n - 1; i >= 0; i--) {
    for (let j = m - 1; j >= 0; j--) {
      table[i * width + j] = a[i] === b[j] ? table[(i + 1) * width + j + 1]! + 1 : Math.max(table[(i + 1) * width + j]!, table[i * width + j + 1]!);
    }
  }
  const rows: DiffRow[] = [];
  let i = 0;
  let j = 0;
  while (i < n && j < m) {
    if (a[i] === b[j]) {
      rows.push({ kind: 'same', text: a[i]!, before: i + 1, after: j + 1 });
      i++;
      j++;
    } else if (table[(i + 1) * width + j]! >= table[i * width + j + 1]!) {
      rows.push({ kind: 'del', text: a[i]!, before: i + 1 });
      i++;
    } else {
      rows.push({ kind: 'add', text: b[j]!, after: j + 1 });
      j++;
    }
  }
  for (; i < n; i++) rows.push({ kind: 'del', text: a[i]!, before: i + 1 });
  for (; j < m; j++) rows.push({ kind: 'add', text: b[j]!, after: j + 1 });
  return rows;
}

/** A line diff of before against after, with unchanged runs longer than the context folded into one gap row. */
export function diffLines(before: string, after: string): DiffRow[] {
  const a = before.split('\n');
  const b = after.split('\n');
  let head = 0;
  while (head < a.length && head < b.length && a[head] === b[head]) head++;
  let tail = 0;
  while (tail < a.length - head && tail < b.length - head && a[a.length - 1 - tail] === b[b.length - 1 - tail]) tail++;
  const rows: DiffRow[] = [
    ...a.slice(0, head).map((text, k): DiffRow => ({ kind: 'same', text, before: k + 1, after: k + 1 })),
    ...lcs(a.slice(head, a.length - tail), b.slice(head, b.length - tail)).map((row) => ({
      ...row,
      before: row.before === undefined ? undefined : row.before + head,
      after: row.after === undefined ? undefined : row.after + head,
    })),
    ...a.slice(a.length - tail).map((text, k): DiffRow => ({ kind: 'same', text, before: a.length - tail + k + 1, after: b.length - tail + k + 1 })),
  ];
  return fold(rows);
}

function fold(rows: DiffRow[]): DiffRow[] {
  const keep = rows.map((row) => row.kind !== 'same');
  const near = keep.map((_, k) => {
    for (let d = -context; d <= context; d++) if (keep[k + d]) return true;
    return false;
  });
  const out: DiffRow[] = [];
  let hidden = 0;
  rows.forEach((row, k) => {
    if (near[k]) {
      if (hidden) out.push({ kind: 'gap', text: String(hidden) });
      hidden = 0;
      out.push(row);
    } else hidden++;
  });
  if (hidden && out.length) out.push({ kind: 'gap', text: String(hidden) });
  return out;
}

/** The count of lines a diff adds and deletes. */
export function changed(rows: DiffRow[]): number {
  return rows.filter((row) => row.kind === 'add' || row.kind === 'del').length;
}
