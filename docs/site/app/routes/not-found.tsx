import { useParams } from 'react-router';
import { PageShell } from '@/components/page-shell';
import { Problem } from '@/components/problem';
import { Button } from '@/kit';
import { clay } from '@/kit/clay-pieces';
import { langOf, prefix } from '@/lib/i18n';
import { ui } from '@/lib/ui';

/** Search metadata shared by the SPA fallback and every rendered 404. */
export function NotFoundMeta() {
  return (
    <>
      <title>Page not found · vxc</title>
      <meta name="robots" content="noindex" />
    </>
  );
}

export default function NotFound() {
  const lang = langOf(useParams().lang);
  const t = ui[lang].notFound;
  return (
    <PageShell foot={null}>
      <NotFoundMeta />
      <Problem piece={clay.unplugged} name={t.title}>
        <Button main size="large" href={`${prefix(lang)}/docs/guide`}>
          {t.back}
        </Button>
      </Problem>
    </PageShell>
  );
}
