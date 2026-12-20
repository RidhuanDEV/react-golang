import { afterEach, describe, expect, it, vi } from 'vitest';
import { jsonResponse } from '../test/http.js';
import { fetchBeritaList } from './api.js';

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('fetchBeritaList', () => {
  it('shows an empty live result as empty, never as mock data', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse(200, { data: [], meta: { total: 0, page: 1, limit: 6, totalPages: 0 } }),
      ),
    );

    const result = await fetchBeritaList({ search: 'tidak-ada' });

    expect(result.isLiveBackend).toBe(true);
    expect(result.response.data).toEqual([]);
  });

  it('falls back to demo data only when the backend is unreachable', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')));

    const result = await fetchBeritaList({ limit: 2 });

    expect(result.isLiveBackend).toBe(false);
    expect(result.response.data.length).toBeGreaterThan(0);
    expect(result.response.data.length).toBeLessThanOrEqual(2);
  });
});
