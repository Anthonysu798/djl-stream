import React from 'react';
import { DocsContainer as BaseContainer } from '@storybook/addon-docs/blocks';
import { djlTheme } from './djl-theme';

export const DocsContainer = ({ children, context }) => (
  <BaseContainer context={context} theme={djlTheme}>
    {children}
  </BaseContainer>
);
