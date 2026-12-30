import { memo } from 'react';
import { Badge, Fold, Icon, KitLink } from '@/kit';
import { Check } from '@/kit/form';
import { Tip } from '@/kit/popups';
import { prefix, type Lang } from '@/lib/i18n';
import { ui } from '@/lib/ui';
import type { RuleInfo } from './engine';

const categoryOrder = ['correctness', 'suspicious', 'style', 'perf', 'restriction', 'pedantic'];

type Props = { lang: Lang; rules: RuleInfo[] | undefined; enabled: string[]; onToggle: (name: string) => void };

/** Every rule of the linter by category, each with a checkbox and a link to its page. It is kept from drawing again while only the code changes. */
export const RulesPanel = memo(function RulesPanel({ lang, rules, enabled, onToggle }: Props) {
  const t = ui[lang].playground;
  const byCategory = categoryOrder.map((category) => ({ category, items: rules?.filter((rule) => rule.category === category) ?? [] })).filter((group) => group.items.length);
  return (
    <div className="pg-rules">
      <Fold
        title={
          <>
            {t.rulesTitle}
            {rules ? (
              <Badge>
                {rules.filter((rule) => enabled.includes(rule.name)).length} / {rules.length}
              </Badge>
            ) : null}
          </>
        }
      >
        <p>{t.rulesLead}</p>
        {byCategory.map((group) => (
          <fieldset key={group.category}>
            <legend>{t.categories[group.category] ?? group.category}</legend>
            {group.items.map((rule) => (
              <div key={rule.name} className="pg-ruleline">
                <div className="pg-rulename">
                  <Tip words={rule.summary}>
                    <span className="pg-pass">
                      <Check checked={enabled.includes(rule.name)} onChange={() => onToggle(rule.name)} label={<code>{rule.name}</code>} />
                    </span>
                  </Tip>
                  {rule.default ? null : <Badge>{t.optIn}</Badge>}
                </div>
                <KitLink className="pg-doc" href={`${prefix(lang)}/docs/guide/linter/rules/${rule.name}`} aria-label={`${rule.name}: ${rule.summary}`}>
                  <Icon name="arrow-up-right" />
                </KitLink>
              </div>
            ))}
          </fieldset>
        ))}
        <p>{t.rulesOnly}</p>
      </Fold>
    </div>
  );
});
