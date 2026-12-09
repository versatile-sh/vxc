import defaultMdxComponents from 'fumadocs-ui/mdx';
import type { MDXComponents } from 'mdx/types';
import { useParams } from 'react-router';
import { langOf, prefix } from '@/lib/i18n';
import { ToolBenchmarks } from './tool-benchmarks';
import { UseCases } from './use-cases';
import { BenchGrid } from './bench-grid';
import { SectionBoundary } from './boundary';
import { CodeTabTrigger } from './code-tabs';
import { CorpusAnchor } from './corpus-link';
import { OssCiMonth } from './oss-ci-month';
import { AcceptanceRun } from './acceptance-board';

function PageLink(props: React.ComponentProps<'a'>) {
  const lang = langOf(useParams().lang);
  const Link = defaultMdxComponents.a;
  const local = props.href?.startsWith('/docs') && !props.href.endsWith('.md');
  return <Link {...props} href={local ? `${prefix(lang)}${props.href}` : props.href} />;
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

export function getMDXComponents(components?: MDXComponents) {
  return {
    ...defaultMdxComponents,
    a: PageLink,
    CodeBlockTabsTrigger: CodeTabTrigger,
    CorpusLink: CorpusAnchor,
    ToolBenchmarks: GuardedToolBenchmarks,
    UseCases: GuardedUseCases,
    BenchGrid: GuardedBenchGrid,
    OssCiMonth: GuardedOssCiMonth,
    AcceptanceRun: GuardedAcceptanceRun,
    ...components,
  } satisfies MDXComponents;
}

export const useMDXComponents = getMDXComponents;

declare global {
  type MDXProvidedComponents = ReturnType<typeof getMDXComponents>;
}
