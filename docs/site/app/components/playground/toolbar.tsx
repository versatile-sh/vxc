import { Button } from '@/kit';
import { Check, Select, TextField } from '@/kit/form';
import { Tip } from '@/kit/popups';
import { Segmented } from '@/kit/segmented';
import type { Lang } from '@/lib/i18n';
import { ui } from '@/lib/ui';
import { useCopy } from '@/lib/use-copy';
import { examples } from './examples';
import type { Shared } from './share';

const passes = ['simplify', 'fumpt', 'imports'] as const;

type Props = { lang: Lang; state: Shared; address: string; example: string; onExample: (id: string) => void; onChange: (patch: Partial<Shared>) => void };

/** The tool, the example, the formatter passes and the button that copies a link to this state. */
export function Toolbar({ lang, state, address, example, onExample, onChange }: Props) {
  const t = ui[lang].playground;
  const share = useCopy(address, 1600);
  return (
    <>
      <div className="pg-bar">
        <Segmented
          label={t.mode}
          value={state.mode}
          choices={[
            { value: 'format', label: <code>vxfmt</code> },
            { value: 'lint', label: <code>vxlint</code> },
          ]}
          onChange={(mode) => onChange({ mode: mode === 'lint' ? 'lint' : 'format' })}
        />
        <Select className="pg-example" label={t.examples} value={example} items={examples.map((item) => ({ value: item.id, label: t.exampleNames[item.id] ?? item.id }))} onChange={onExample} />
        {state.mode === 'format' ? (
          <fieldset className="pg-passes">
            <legend className="k-hidden">{t.optionsLabel}</legend>
            {passes.map((key) => (
              <Tip key={key} words={t.options[key].hint}>
                <span className="pg-pass">
                  <Check checked={state[key]} onChange={(on) => onChange({ [key]: on })} label={<code>{t.options[key].name}</code>} />
                </span>
              </Tip>
            ))}
          </fieldset>
        ) : null}
        <Button quiet icon="link" className="pg-share" onClick={share.copy}>
          <span className="pg-swap" data-done={share.state === 'copied' || undefined}>
            <span>{t.share}</span>
            <span>{t.shared}</span>
          </span>
        </Button>
        <span className="k-hidden" role="status">
          {share.state === 'copied' ? t.shared : ''}
        </span>
      </div>
      {share.state === 'failed' ? <TextField label={t.share} readOnly value={address} onFocus={(event) => event.currentTarget.select()} /> : null}
    </>
  );
}
