import type { ComponentProps } from 'react';
import { useParams } from 'react-router';
import { docsMenuLabel, SiteHeader } from '@/components/site-header';
import { DocsMenu } from '@/kit/docs/docs-menu';
import { langOf } from '@/lib/i18n';

/** The header slot of the docs layout: the site header with the button of the docs menu, kept apart so the other pages do not load the sidebar. */
export function DocsHeader(props: ComponentProps<'header'>) {
  return <SiteHeader {...props} leading={<DocsMenu label={docsMenuLabel(langOf(useParams().lang))} />} />;
}
