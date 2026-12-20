import type { ComponentProps } from 'react';
import { useParams } from 'react-router';
import { SidebarTrigger } from 'fumadocs-ui/layouts/notebook/slots/sidebar';
import { SiteHeader, words } from '@/components/site-header';
import { langOf } from '@/lib/i18n';
import { iconButton } from '@/lib/skin';

/** The header slot of the docs layout. */
export function DocsHeader(props: ComponentProps<'header'>) {
  const w = words[langOf(useParams().lang)];
  return <SiteHeader {...props} docs leading={<SidebarTrigger className={`${iconButton()} site-icon site-sidebar-trigger`} aria-label={w.sidebar} />} />;
}
