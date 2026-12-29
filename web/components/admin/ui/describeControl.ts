import { cloneElement, Fragment, isValidElement, ReactNode } from 'react';

type ControlProps = {
  status?: string;
  'aria-describedby'?: string;
  'aria-invalid'?: boolean;
};

// Tells screen readers what everybody else sees around a control: the text that
// explains it, and that it is marked as wrong.
export const describeControl = (
  control: ReactNode,
  textId: string | undefined,
  isInvalid = false,
): ReactNode => {
  if (!isValidElement<ControlProps>(control)) return control;
  if (typeof control.type === 'string' || control.type === Fragment) return control;
  const { status, 'aria-describedby': own, 'aria-invalid': invalid } = control.props;
  const added: ControlProps = {};
  if (textId && !own) added['aria-describedby'] = textId;
  if ((isInvalid || status === 'error') && invalid === undefined) added['aria-invalid'] = true;
  return Object.keys(added).length ? cloneElement(control, added) : control;
};
