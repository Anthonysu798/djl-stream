import { FC, ReactNode } from 'react';
import { Slider } from 'antd';
import { Field } from './Field';
import styles from './SliderField.module.scss';

export type SliderFieldProps = {
  label: string;
  tip?: ReactNode;
  value: number;
  min: number;
  max: number;
  // null limits the value to the marks.
  step?: number | null;
  stops?: number[];
  disabled?: boolean;
  // The value in words: large reading first, then what it is good for.
  reading: ReactNode;
  note?: ReactNode;
  startLabel?: ReactNode;
  endLabel?: ReactNode;
  footer?: ReactNode;
  onChange: (value: number) => void;
  // Fires once the thumb is let go, for values that save themselves.
  onChangeComplete?: (value: number) => void;
};

// A slider that says what its position means.
export const SliderField: FC<SliderFieldProps> = ({
  label,
  tip,
  reading,
  note,
  stops,
  step = 1,
  startLabel,
  endLabel,
  footer,
  ...slider
}) => (
  <Field label={label} tip={tip} footer={footer}>
    <div className={styles.reading}>
      <strong>{reading}</strong>
      {note && <span>{note}</span>}
    </div>
    <Slider
      {...slider}
      className={styles.slider}
      step={step}
      marks={stops && Object.fromEntries(stops.map(stop => [stop, ' ']))}
      tooltip={{ open: false }}
      ariaLabelForHandle={label}
    />
    {(startLabel || endLabel) && (
      <div className={styles.ends}>
        <span>{startLabel}</span>
        <span>{endLabel}</span>
      </div>
    )}
  </Field>
);
