import { use, useId, useState } from 'react';
import { Button, Facts, Fold } from '@/kit';
import { Select } from '@/kit/form';
import { gridCopy } from '@/lib/grid-copy';
import {
  defaultSort,
  filterRows,
  firstDirection,
  orderKeys,
  modes,
  organize,
  type Filters,
  type GridRow,
  type OrderKey,
  type Sort,
} from '@/lib/grid-model';
import { defaultQuery, isDefaultQuery, readQuery, writeQuery, type GridChoices, type GridQuery } from '@/lib/grid-query';
import { nextSort } from '@/lib/sort';
import { useHydrated } from '@/lib/use-hydrated';
import { useSearch } from '@/lib/use-search';
import { CaseCard } from './grid-card';
import { GridContext, PartsContext } from './grid-context';
import { Strip } from './grid-strip';
import { CaseTable } from './grid-table';
import { SortStatus } from './sort-head';
import '../bench.css';

function Filter({ name, label, value, options, names, onChange }: { name: string; label: string; value: string; options: string[]; names: Record<string, string>; onChange: (v: string) => void }) {
  if (options.length < 3) return null;
  return (
    <div className="grid-filter" data-group={name}>
      <Select label={label} value={value} items={options.map((v) => ({ value: v, label: names[v] ?? v }))} onChange={onChange} />
    </div>
  );
}

/** The benchmark grid: filters and sort, the savings strip, then each tier group with one explanation card and one sortable table per case, each row opening to how it was measured. */
export function BenchGrid() {
  const ctx = use(GridContext);
  const dock = useId();
  const [search, setSearch] = useSearch();
  const [selected, setSelected] = useState<string | null>(null);
  const [sorted, setSorted] = useState(false);
  const ready = useHydrated();
  if (!ctx) return null;
  const { grid, bench, lang } = ctx;
  const t = gridCopy[lang];
  if (!grid.rows.length) return grid.remeasuring ? <p className="grid-empty bx k-card bx-box not-prose" data-vxc-data="">{t.remeasuring(grid.remeasuring)}</p> : null;
  const distinct = (pick: (r: GridRow) => string) => ['all', ...new Set(grid.rows.map(pick))];
  const names = (values: string[], f: (v: string) => string) => ({ ...Object.fromEntries(values.map((v) => [v, f(v)])), all: t.filters.all });
  const tools = distinct((r) => r.tool);
  const tierOptions = distinct((r) => r.tier);
  const useCases = distinct((r) => r.use_case);
  const corpora = distinct((r) => r.corpus);
  const scenarios = ['all', ...modes.filter((m) => grid.rows.some((r) => r.mode === m))];
  const choices: GridChoices = { tool: tools, tier: tierOptions, useCase: useCases, corpus: corpora, mode: scenarios };
  const { filters, sort } = readQuery(search, choices);
  const visible = filterRows(grid.rows, filters);
  const blocks = organize(visible, sort);
  const update = (next: Partial<GridQuery>) => setSearch(writeQuery(search, { filters, sort, ...next }));
  const set = (key: keyof Filters) => (v: string) => update({ filters: { ...filters, [key]: v } });
  const order = (next: Sort) => update({ sort: next });
  const onSort = (key: OrderKey) => {
    setSorted(true);
    order(nextSort(sort, key, firstDirection));
  };
  const orderNames: Record<string, string> = { ...Object.fromEntries(orderKeys.map((k) => [k, k === 'tool' || k === 'scenario' ? '' : t.heads[k].label])), ratio: t.sort.speedup, tool: t.sort.tool, scenario: t.sort.scenario };
  const filtered = !isDefaultQuery({ filters, sort: defaultSort });
  return (
    <PartsContext value={{ grid, bench, lang, t }}>
      <section className="bench-grid bx not-prose" data-vxc-data="" aria-label={t.label} data-ready={ready || undefined} onKeyDown={(e) => e.key === 'Escape' && setSelected(null)}>
        {grid.summary ? <Strip s={grid.summary} /> : null}
        <div className="grid-filters bx-controls">
          <Filter name="tool" label={t.filters.tool} value={filters.tool} options={tools} names={names(tools, (v) => v)} onChange={set('tool')} />
          <Filter name="tier" label={t.filters.tier} value={filters.tier} options={tierOptions} names={names(tierOptions, (v) => t.filters.tierName[v] ?? v)} onChange={set('tier')} />
          <Filter name="use-case" label={t.filters.useCase} value={filters.useCase} options={useCases} names={names(useCases, (v) => t.filters.useCases[v] ?? v)} onChange={set('useCase')} />
          <Filter name="corpus" label={t.filters.corpus} value={filters.corpus} options={corpora} names={names(corpora, (v) => bench.corpora.find((c) => c.id === v)?.name ?? v)} onChange={set('corpus')} />
          <Filter name="scenario" label={t.filters.mode} value={filters.mode} options={scenarios} names={names(scenarios, (v) => t.modes[v as keyof typeof t.modes]?.name ?? v)} onChange={set('mode')} />
          <div className="grid-filter" data-group="sort">
            <Select label={t.sort.label} value={sort.key} items={orderKeys.map((k) => ({ value: k, label: orderNames[k]! }))} onChange={(key) => order({ key: key as OrderKey, dir: firstDirection[key as OrderKey] })} />
          </div>
        </div>
        <p className="grid-count bx-muted" role="status">
          {t.sort.count(visible.length, grid.rows.length)}
        </p>
        <SortStatus text={sorted ? t.sort.announce(orderNames[sort.key] ?? sort.key, sort.dir) : ''} />
        <div>
          <Fold title={t.method.title}>
            <Facts items={orderKeys.flatMap((k) => (k === 'tool' || k === 'scenario' ? [] : [[t.heads[k].label, t.heads[k].tip]]))} />
          </Fold>
        </div>
        {blocks.length === 0 ? (
          <p className="grid-empty">
            {t.empty}{' '}
            {filtered ? (
              <Button size="small" className="grid-reset" onClick={() => update({ filters: defaultQuery.filters })}>
                {t.sort.reset}
              </Button>
            ) : null}
          </p>
        ) : null}
        {blocks.map((b) => (
          <section key={b.group} className="grid-group bx" data-group-kind={b.group} aria-labelledby={`${dock}-${b.group}`}>
            <div className="bx-head">
              <h2 id={`${dock}-${b.group}`}>{t.groups[b.group].title}</h2>
              <p className="grid-group-note bx-muted">{t.groups[b.group].note}</p>
            </div>
            {b.cases.map((c) => (
              <section key={c.id} className="grid-case bx" data-case={c.id}>
                <CaseCard id={`${dock}-${b.group}-${c.id}`} info={grid.cases[c.id]} rows={c.rows} />
                <CaseTable id={`${dock}-${b.group}-${c.id}`} rows={c.rows} sort={sort} onSort={onSort} selected={selected} onSelect={setSelected} dock={dock} />
              </section>
            ))}
          </section>
        ))}
      </section>
    </PartsContext>
  );
}
