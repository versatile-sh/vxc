import defaultMdxComponents from 'fumadocs-ui/mdx';
import type { MDXComponents } from 'mdx/types';
import { useParams } from 'react-router';
import { Fold } from '@/kit';
import { langOf, prefix } from '@/lib/i18n';
import { ToolBenchmarks } from './tool-benchmarks';
import { UseCases } from './use-cases';
import { BenchGrid } from './bench-grid';
import { SectionBoundary } from './boundary';
import { CodeTabTrigger } from './code-tabs';
import { CorpusAnchor } from './corpus-link';
import { OssCiMonth } from './oss-ci-month';
import { AcceptanceParityRun, AcceptanceRun } from './acceptance-board';
import { ProvenPairs } from './verdicts';

function PageLink(props: React.ComponentProps<'a'>) {
  const lang = langOf(useParams().lang);
  const Link = defaultMdxComponents.a;
  const local = props.href?.startsWith('/docs') && !props.href.endsWith('.md');
  return <Link {...props} href={local ? `${prefix(lang)}${props.href}` : props.href} />;
}

const WIDE = { en: (rows: string) => `Full table, ${rows} rows`, 'pt-br': (rows: string) => `Tabela completa, ${rows} linhas` };

/** A table of raw numbers, closed until somebody asks for it. */
function WideTable({ rows, children }: { rows: string; children: React.ReactNode }) {
  return (
    <div className="bx">
      <Fold title={WIDE[langOf(useParams().lang)](rows)}>{children}</Fold>
    </div>
  );
}

function Guarded<P extends object>(Widget: React.ComponentType<P>) {
  return function GuardedWidget(props: P) {
    return (
      <SectionBoundary lang={langOf(useParams().lang)}>
        <Widget {...props} />
      </SectionBoundary>
    );
  };
}

const GuardedToolBenchmarks = Guarded(ToolBenchmarks);
const GuardedUseCases = Guarded(UseCases);
const GuardedBenchGrid = Guarded(BenchGrid);
const GuardedOssCiMonth = Guarded(OssCiMonth);
const GuardedAcceptanceRun = Guarded(AcceptanceRun);
const GuardedAcceptanceParity = Guarded(AcceptanceParityRun);
const GuardedProvenPairs = Guarded(ProvenPairs);

export function getMDXComponents(components?: MDXComponents) {
  return {
    ...defaultMdxComponents,
    a: PageLink,
    CodeBlockTabsTrigger: CodeTabTrigger,
    CorpusLink: CorpusAnchor,
    WideTable,
    ToolBenchmarks: GuardedToolBenchmarks,
    UseCases: GuardedUseCases,
    BenchGrid: GuardedBenchGrid,
    OssCiMonth: GuardedOssCiMonth,
    AcceptanceRun: GuardedAcceptanceRun,
    AcceptanceParity: GuardedAcceptanceParity,
    ProvenPairs: GuardedProvenPairs,
    ...components,
  } satisfies MDXComponents;
}

export const useMDXComponents = getMDXComponents;

declare global {
  type MDXProvidedComponents = ReturnType<typeof getMDXComponents>;
}
