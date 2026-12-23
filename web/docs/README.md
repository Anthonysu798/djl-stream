# Building an admin settings page

How a setting in the admin is put together. The [component guide](../components/_COMPONENT_HOW_TO.md) and [DESIGN.md](../../DESIGN.md) cover the general conventions.

## Where the data comes from

- `ServerStatusContext` (`utils/server-status-context`) loads `/api/admin/serverconfig` when the admin opens and refreshes the server status on a timer. Forms read their saved values from its `serverConfig`.
- Each setting has its own API endpoint. After a successful save, call `setFieldInConfigState` from the same context, so the rest of the admin sees the new value.

## Layout

- `PageHeader` and `Panel` from `components/admin/ui/AdminPage` give a page its title, description and sections.
- `Field` from `components/admin/ui/Field` is one setting: the label and a one-sentence explanation on the left, the control on the right.

## Controls

- `TextFieldWithSubmit` edits a text setting. It shows a save button once the value changes, validates it, sends it to `apiPath` and updates `serverConfig`.
- `ToggleSwitch` with `useSubmit` does the same for an on/off setting and saves as soon as it is switched.
- For anything else, keep the edited value in `useDraft` or `useDraftFields`. They follow the saved value until someone edits it. `components/admin/config/server/EditStorage.tsx` is an example of a group with one save button.

## Showing the result of a save

Use `useSubmitStatus` with `FormStatusIndicator`. `ResetYP.tsx` is a small example.

## Text and styling

- Every string goes through `t()` with a key in `types/localization.ts` and `i18n/en/translation.json`.
- Component styles live in a `.module.scss` file beside the component. Ant Design is themed through the tokens in `components/theme/AntdProvider.tsx`, and `styles/ant-overrides.scss` holds only what tokens cannot express.
- An Ant Design component that the project doesn't use yet has to be added to `build-scripts/extract-antd-styles.js`, followed by `npm run antd:extract`.
