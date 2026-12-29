import { FC } from 'react';
import { InputNumber } from 'antd';

export type PaceInputProps = {
  id: string;
  value: number;
  max: number;
  onChange: (value: number) => void;
  'aria-describedby'?: string;
};

// How many emails go out in an hour or on a day. Emptied, it stays as it was.
export const PaceInput: FC<PaceInputProps> = ({ id, value, max, onChange, ...rest }) => (
  <InputNumber
    aria-describedby={rest['aria-describedby']}
    id={id}
    min={1}
    max={max}
    precision={0}
    value={value}
    onChange={next => onChange(next ?? value)}
  />
);
