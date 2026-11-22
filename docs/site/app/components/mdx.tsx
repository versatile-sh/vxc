import defaultMdxComponents from 'fumadocs-ui/mdx';
import type { MDXComponents } from 'mdx/types';
import { useParams } from 'react-router';
import { langOf, prefix } from '@/lib/i18n';
import { ToolBenchmarks } from './tool-benchmarks';
import { UseCases } from './use-cases';

function PageLink(props: React.ComponentProps<'a'>) {
  const lang = langOf(useParams().lang);
  const Link = defaultMdxComponents.a;
  const local = props.href?.startsWith('/docs') && !props.href.endsWith('.md');
  return <Link {...props} href={local ? `${prefix(lang)}${props.href}` : props.href} />;
}

export function getMDXComponents(components?: MDXComponents) {
  return {
    ...defaultMdxComponents,
    a: PageLink,
    ToolBenchmarks,
    UseCases,
    ...components,
  } satisfies MDXComponents;
}

export const useMDXComponents = getMDXComponents;

declare global {
  type MDXProvidedComponents = ReturnType<typeof getMDXComponents>;
}
