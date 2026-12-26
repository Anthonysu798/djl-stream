import { FC } from 'react';
import { Loader } from '../../ui/Loader/Loader';
import styles from './ChatTextField.module.scss';

// In the panel of the emoji picker until the picker is there.
export const PickerLoading: FC = () => (
  <div className={styles.pickerLoading}>
    <Loader />
  </div>
);
