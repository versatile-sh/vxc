import { useId, type ReactNode } from 'react';
import { ChevronDown } from 'lucide-react';

type Control = { id: string; className: string; 'aria-describedby'?: string; 'aria-invalid'?: true };

type FieldProps = {
  label: string;
  hint?: ReactNode;
  invalid?: boolean;
  inline?: boolean;
  hideLabel?: boolean;
  chevron?: boolean;
  children: (control: Control) => ReactNode;
};

/** A labelled form control: the label, the control as a bubble field and an optional hint tied to it; the caller spreads the control props onto its input or select. Inline puts the label left of a short control. */
export function Field({ label, hint, invalid = false, inline = false, hideLabel = false, chevron = false, children }: FieldProps) {
  const uid = useId();
  const hintId = `${uid}-hint`;
  const control: Control = { id: `${uid}-control`, className: 'field-control bubble', 'aria-describedby': hint ? hintId : undefined, 'aria-invalid': invalid || undefined };
  return (
    <div className="field" data-inline={inline || undefined}>
      <label htmlFor={control.id} className={hideLabel ? 'sr-only' : 'field-label'}>
        {label}
      </label>
      <div className="field-box">
        {children(control)}
        {chevron ? <ChevronDown className="field-chevron" aria-hidden="true" /> : null}
      </div>
      {hint ? (
        <p id={hintId} className="field-hint">
          {hint}
        </p>
      ) : null}
    </div>
  );
}
