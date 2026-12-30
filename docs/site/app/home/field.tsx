import { useId } from 'react';
import { RoundButton, vars } from '@/kit';
import { parseField, sliderShare, sliderValue, stepText, type FieldSpec } from '@/lib/savings-view';
import '@/kit/styles/slider.css';

type FieldProps = {
  label: string;
  text: string;
  spec: FieldSpec;
  hint: string;
  less: string;
  more: string;
  say?: ((value: number) => string) | undefined;
  onChange: (text: string) => void;
};

/** One number as a slider and as a typed value between two keys: both are the same value, and a typed one may leave the scale. */
export function Field({ label, text, spec, hint, less, more, say, onChange }: FieldProps) {
  const id = useId();
  const value = parseField(text);
  const slid = Number(sliderValue(text, spec));
  const least = value !== null && value <= spec.min;
  return (
    <div className="vxc-field">
      <label id={`${id}-label`} className="k-field-label" htmlFor={id}>
        {label}
      </label>
      <span className="vxc-typed">
        <RoundButton icon="minus" size="small" label={less} aria-disabled={least || undefined} onClick={() => !least && onChange(stepText(text, spec, -1))} />
        <input
          id={id}
          className="k-input"
          type="number"
          inputMode="decimal"
          min={spec.min}
          step={spec.step}
          value={text}
          aria-invalid={value === null || undefined}
          aria-describedby={value === null ? `${id}-hint` : undefined}
          onChange={({ target }) => onChange(target.value)}
        />
        <RoundButton icon="plus" size="small" label={more} onClick={() => onChange(stepText(text, spec, 1))} />
      </span>
      <span className="k-slider">
        <input
          className="k-slider-control"
          type="range"
          min={spec.min}
          max={spec.max}
          step={spec.step}
          value={slid}
          aria-labelledby={`${id}-label`}
          aria-valuetext={say?.(slid)}
          style={vars({ '--part': sliderShare(text, spec) })}
          onChange={({ target }) => onChange(String(Number(target.value)))}
        />
      </span>
      {value === null ? (
        <span id={`${id}-hint`} className="k-hidden">
          {hint}
        </span>
      ) : null}
    </div>
  );
}
