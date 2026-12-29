import { PlatformOperator } from '../../../interfaces/platform';
import { usePlatformInfo } from '../session';

// Where a contact leads, or nothing for one that is neither an email address nor
// a secure page. The server checks it as well, but what ends up in a link is
// checked where the link is made.
export const contactLink = (contact: string): string | undefined => {
  if (/^https:\/\/[^\s/]/.test(contact)) return contact;
  return /^[^\s@?&]+@[^\s@?&]+$/.test(contact) ? `mailto:${contact}` : undefined;
};

const NOBODY: PlatformOperator = {
  name: '',
  address: '',
  contact: '',
  law: '',
  privacyPerson: '',
  privacyContact: '',
};

export type Operator = PlatformOperator & {
  // Undefined while there is no contact that a link can lead to.
  link?: string;
  // The contact for personal data and its link. The general one without another.
  privacyLink?: string;
};

// Who runs this site. Every field is empty until the operator has filled it in
// under Platform settings in the admin, and until the server has answered.
export const useOperator = (): Operator => {
  const operator = { ...NOBODY, ...usePlatformInfo()?.operator };
  const link = contactLink(operator.contact);
  const privacyLink = contactLink(operator.privacyContact);
  if (privacyLink) return { ...operator, link, privacyLink };
  return { ...operator, link, privacyLink: link, privacyContact: operator.contact };
};
