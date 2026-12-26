import { Account } from './account';
import { Channel } from './channel';
import { Creator } from './creator';
import { Discover } from './discover';
import { Info } from './info';
import { Operator } from './operator';
import { Errors, Shell } from './shell';

// The texts of the site, one file per part of it.
export const Platform = {
  Shell,
  Errors,
  Discover,
  Channel,
  Account,
  Creator,
  Info,
  Operator,
} as const;
