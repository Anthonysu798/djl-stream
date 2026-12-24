import { readVerdict } from '../components/admin/overview/health';
import { gaugeTone } from '../components/admin/overview/Gauge';
import { activeNavKey, buildNavigation } from '../components/admin/shell/navigation';

const t = (key: string) => key;

const navigation = (overrides = {}) =>
  buildNavigation({
    t,
    chatDisabled: false,
    federationEnabled: true,
    pendingFeatureRequests: 0,
    plugins: [],
    upgradeVersion: '',
    ...overrides,
  });

const routes = (overrides = {}) =>
  navigation(overrides).flatMap(group => group.items.map(item => item.href));

describe('admin navigation', () => {
  it('lists follower pages only while federation is on', () => {
    expect(routes()).toContain('/admin/federation/followers');
    expect(routes({ federationEnabled: false })).not.toContain('/admin/federation/followers');
  });

  it('lists the upgrade page only when there is an upgrade', () => {
    expect(routes()).not.toContain('/admin/upgrade');
    expect(routes({ upgradeVersion: '9.9.9' })).toContain('/admin/upgrade');
  });

  it('gives every page its own active marker', () => {
    const groups = navigation({ upgradeVersion: '9.9.9' });
    groups
      .flatMap(group => group.items)
      .forEach(item => expect(activeNavKey(groups, item.href)).toBe(item.key));
  });
});

describe('health verdict', () => {
  const health = { healthy: true, healthPercentage: 99, message: '', representation: 100 };

  it('is quiet when there is nothing to judge', () => {
    expect(readVerdict(null, false, t).tone).toBe('quiet');
    expect(readVerdict(null, true, t).tone).toBe('quiet');
  });

  it('follows what the server reports', () => {
    expect(readVerdict(health, true, t).tone).toBe('ok');
    const trouble = { ...health, healthy: false, message: 'The CPU usage is over 90%.' };
    const verdict = readVerdict(trouble, true, t);
    expect(verdict.tone).toBe('error');
    expect(verdict.reason).toBe(trouble.message);
    expect(verdict.fix.href).toContain('/admin/hardware-info');
  });
});

describe('health verdict while reconnecting', () => {
  it('says so before anything else', () => {
    const health = { healthy: true, healthPercentage: 99, message: '', representation: 100 };
    const verdict = readVerdict(health, true, t, 5, 20);
    expect(verdict.tone).toBe('warning');
    expect(verdict.title).toBe('Admin.Health.reconnectingTitle');
  });
});

describe('gaugeTone', () => {
  it('changes at the thresholds', () => {
    expect([84, 85, 95].map(value => gaugeTone(value, 85, 95))).toEqual(['ok', 'warning', 'error']);
  });
});
