import { Component, type ErrorInfo, type ReactNode } from 'react';
import type { Lang } from '@/lib/i18n';

const message: Record<Lang, string> = {
  en: 'This part of the page could not be shown. The rest of the page still works; reload to try again.',
  'pt-br': 'Esta parte da página não pôde ser exibida. O resto da página continua funcionando; recarregue para tentar de novo.',
};

type Props = { lang: Lang; children?: ReactNode };

/** Keeps a render error inside one widget: the widget shows a short notice and the rest of the page stays up. */
export class SectionBoundary extends Component<Props, { failed: boolean }> {
  public override state = { failed: false };

  public static getDerivedStateFromError() {
    return { failed: true };
  }

  public override componentDidCatch(error: Error, info: ErrorInfo) {
    console.error(error, info.componentStack);
  }

  public override render() {
    if (this.state.failed) return <p className="section-failed bubble" role="status">{message[this.props.lang]}</p>;
    return this.props.children;
  }
}
