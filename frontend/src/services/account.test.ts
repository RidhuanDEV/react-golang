import { describe, expect, it } from 'vitest';
import { takeAccountLinkFromUrl } from './account.js';

describe('takeAccountLinkFromUrl', () => {
  it('reads a reset link and removes the single-use token from the address bar', () => {
    window.history.replaceState(null, '', '/reset-password?token=abc%2B123');

    expect(takeAccountLinkFromUrl()).toEqual({ kind: 'reset-password', token: 'abc+123' });
    expect(window.location.pathname).toBe('/');
    expect(window.location.search).toBe('');
  });

  it('ignores other pages and links without a token', () => {
    window.history.replaceState(null, '', '/verify-email');
    expect(takeAccountLinkFromUrl()).toBeNull();

    window.history.replaceState(null, '', '/some/page?token=x');
    expect(takeAccountLinkFromUrl()).toBeNull();
    expect(window.location.search).toBe('?token=x');
  });
});
