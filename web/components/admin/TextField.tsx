import { FC, ReactNode, useState } from 'react';
import { useTranslation } from '../../utils/i18n';
import { Input, InputNumber, Button } from 'antd';
import { CircleIcon, Tick02Icon } from '@hugeicons/core-free-icons';
import { FieldUpdaterFunc } from '../../types/config-section';
import { StatusState, STATUS_ERROR } from '../../utils/input-statuses';
import { FormStatusIndicator } from './FormStatusIndicator';
import { Field as FieldRow, FieldFooter } from './ui/Field';
import { Reveal } from './ui/Reveal';
import { Icon } from '../ui/Icon/Icon';
import { Localization } from '../../types/localization';
import styles from './TextField.module.scss';
import { PASSWORD_COMPLEXITY_RULES, REGEX_PASSWORD } from '../../utils/config-constants';

export const TEXTFIELD_TYPE_TEXT = 'default';
export const TEXTFIELD_TYPE_PASSWORD = 'password'; // Input.Password
export const TEXTFIELD_TYPE_NUMBER = 'numeric'; // InputNumber
export const TEXTFIELD_TYPE_TEXTAREA = 'textarea'; // Input.TextArea
export const TEXTFIELD_TYPE_URL = 'url';

export type TextFieldProps = {
  fieldName: string;

  onSubmit?: () => void;
  onPressEnter?: () => void;
  onHandleSubmit?: () => void;
  className?: string;
  disabled?: boolean;
  label?: string;
  maxLength?: number;
  // The least a number can be, and what it counts.
  min?: number;
  unit?: string;
  pattern?: string;
  placeholder?: string;
  required?: boolean;
  status?: StatusState;
  tip?: string;
  type?: string;
  useTrim?: boolean;
  useTrimLead?: boolean;
  value?: string | number;
  hasComplexityRequirements?: boolean;
  // Replaces the status line under the control.
  footer?: ReactNode;
  onBlur?: FieldUpdaterFunc;
  onChange?: FieldUpdaterFunc;
};

type PasswordRule = { min?: number; max?: number; pattern?: RegExp };

const meetsRule = ({ min, max, pattern }: PasswordRule, password: string) =>
  (!min || password.length >= min) &&
  (!max || password.length <= max) &&
  (!pattern || pattern.test(password));

export const TextField: FC<TextFieldProps> = ({
  className = '',
  disabled = false,
  fieldName,
  label = '',
  maxLength = 255,
  min = 1,
  unit,
  onBlur = () => {},
  onChange = () => {},
  onPressEnter = () => {},
  onHandleSubmit = () => {},
  pattern = '',
  placeholder = '',
  required = false,
  status = null,
  tip = '',
  type = TEXTFIELD_TYPE_TEXT,
  useTrim = false,
  value = '',
  hasComplexityRequirements = false,
  footer,
}) => {
  const { t } = useTranslation();
  const [isEditingPassword, setIsEditingPassword] = useState(false);
  const handleChange = (e: any) => {
    // if an extra onChange handler was sent in as a prop, let's run that too.
    if (onChange) {
      const val = type === TEXTFIELD_TYPE_NUMBER ? e : e.target.value;
      setIsEditingPassword(true);
      onChange({ fieldName, value: useTrim ? val.trim() : val });
    }
  };

  // if you blur a required field with an empty value, restore its original value in state (parent's state), if an onChange from parent is available.
  const handleBlur = (e: any) => {
    const val = e.target.value;
    if (onBlur) {
      onBlur({ value: val });
    }
  };

  const handlePressEnter = () => {
    if (onPressEnter) {
      onPressEnter();
    }
  };
  // display the appropriate Ant text field
  let Field = Input as
    typeof Input | typeof InputNumber | typeof Input.TextArea | typeof Input.Password;
  let fieldProps = {};
  if (type === TEXTFIELD_TYPE_TEXTAREA) {
    Field = Input.TextArea;
    fieldProps = {
      autoSize: { minRows: 3, maxRows: 12 },
    };
  } else if (type === TEXTFIELD_TYPE_PASSWORD) {
    Field = Input.Password;
    fieldProps = {
      visibilityToggle: true,
    };
  } else if (type === TEXTFIELD_TYPE_NUMBER) {
    Field = InputNumber;
    fieldProps = {
      type: 'number',
      min,
      suffix: unit,
      max: 10 ** maxLength - 1,
    };
  } else if (type === TEXTFIELD_TYPE_URL) {
    fieldProps = {
      type: 'url',
      pattern,
    };
  }

  const fieldId = `field-${fieldName}`;

  const isInvalid = status?.type === STATUS_ERROR;
  const isStacked = type === TEXTFIELD_TYPE_TEXTAREA;

  if (hasComplexityRequirements) {
    const password = `${value ?? ''}`;
    const isValidPassword = REGEX_PASSWORD.test(password);
    return (
      <FieldRow label={label} tip={tip} htmlFor={fieldId} required={required}>
        <Input.Password
          id={fieldId}
          className={`field ${className} ${fieldId}`}
          autoComplete="new-password"
          onChange={handleChange}
          onBlur={handleBlur}
          placeholder={placeholder}
          onPressEnter={() => isValidPassword && onHandleSubmit()}
          disabled={disabled}
          aria-describedby={`${fieldId}-rules`}
          value={password}
        />
        <Reveal open={isEditingPassword && !isValidPassword}>
          <ul className={styles.rules} id={`${fieldId}-rules`}>
            {PASSWORD_COMPLEXITY_RULES.map(rule => {
              const isMet = meetsRule(rule, password);
              return (
                <li key={rule.message} data-met={isMet || undefined}>
                  <Icon icon={isMet ? Tick02Icon : CircleIcon} size={14} />
                  {rule.message}
                </li>
              );
            })}
          </ul>
        </Reveal>
        <FieldFooter open={isEditingPassword || !!status}>
          <FormStatusIndicator status={status} />
          <Button type="primary" size="small" onClick={onHandleSubmit} disabled={!isValidPassword}>
            {t(Localization.Admin.Form.save)}
          </Button>
        </FieldFooter>
      </FieldRow>
    );
  }

  return (
    <FieldRow
      label={label}
      tip={tip}
      htmlFor={fieldId}
      required={required}
      stacked={isStacked}
      footer={
        footer ?? (
          <FieldFooter open={!!status}>{<FormStatusIndicator status={status} />}</FieldFooter>
        )
      }
    >
      <Field
        id={fieldId}
        className={`field ${className} ${fieldId} ${styles.input}`}
        {...fieldProps}
        {...(type !== TEXTFIELD_TYPE_NUMBER && { allowClear: true })}
        placeholder={placeholder}
        maxLength={maxLength}
        onChange={handleChange}
        onBlur={handleBlur}
        onPressEnter={handlePressEnter}
        disabled={disabled}
        aria-required={required || undefined}
        aria-invalid={isInvalid || undefined}
        value={value as number | (readonly string[] & number)}
      />
    </FieldRow>
  );
};
