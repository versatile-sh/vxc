import { useId, type CSSProperties } from 'react';
import { Minus, Plus } from 'lucide-react';
import { iconButton } from '@/lib/skin';
import { parseField, sliderShare, sliderValue, stepText, type FieldSpec } from '@/lib/savings-view';

type SliderFieldProps = {
  label: string;
  text: string;
  spec: FieldSpec;
  invalid: boolean;
  hint: string;
  decrease: string;
  increase: string;
  valueText?: (value: number) => string;
  onChange: (text: string) => void;
};

/** One number as a range slider and a stepper (minus, a number input, plus) that are the same value: typing moves the slider, dragging fills the input, and a typed value outside the range parks the thumb at an end. Both controls take the one label as their name; an empty or negative text marks the input invalid and says why in words only a screen reader hears. */
export function SliderField({ label, text, spec, invalid, hint, decrease, increase, valueText, onChange }: SliderFieldProps) {
  const uid = useId();
  const labelId = `${uid}-label`;
  const inputId = `${uid}-input`;
  const hintId = `${uid}-hint`;
  const value = parseField(text);
  const atMin = value !== null && value <= spec.min;
  const slid = Number(sliderValue(text, spec));
  return (
    <div className="savings-field">
      <div className="savings-row">
        <label id={labelId} htmlFor={inputId} className="savings-label">
          {label}
        </label>
        <div className="savings-stepper">
          <button type="button" className={`${iconButton({ size: 'md' })} savings-bump`} aria-label={decrease} aria-disabled={atMin || undefined} onClick={() => !atMin && onChange(stepText(text, spec, -1))}>
            <Minus aria-hidden="true" />
          </button>
          <input
            id={inputId}
            className="field-control bubble savings-input"
            type="number"
            inputMode="decimal"
            min={spec.min}
            step={spec.step}
            value={text}
            aria-invalid={invalid || undefined}
            aria-describedby={invalid ? hintId : undefined}
            onChange={(event) => onChange(event.target.value)}
          />
          <button type="button" className={`${iconButton({ size: 'md' })} savings-bump`} aria-label={increase} onClick={() => onChange(stepText(text, spec, 1))}>
            <Plus aria-hidden="true" />
          </button>
        </div>
        <div className="savings-slider" style={{ '--p': sliderShare(text, spec) } as CSSProperties}>
          <span className="savings-rail round" aria-hidden="true">
            <span className="savings-fill" />
          </span>
          <span className="savings-thumb round" aria-hidden="true" />
          <input type="range" aria-labelledby={labelId} aria-valuetext={valueText?.(slid)} min={spec.min} max={spec.max} step={spec.step} value={slid} onChange={(event) => onChange(String(Number(event.target.value)))} />
        </div>
      </div>
      {invalid ? (
        <span id={hintId} className="sr-only">
          {hint}
        </span>
      ) : null}
    </div>
  );
}
