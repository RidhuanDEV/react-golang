import { describe, expect, it } from 'vitest';
import { jsonResponse } from '../test/http.js';
import { readErrorMessage } from './http.js';

describe('readErrorMessage', () => {
  it('adds the request id to server errors so a report can be traced in the logs', async () => {
    const res: Response = jsonResponse(500, {
      message: 'Terjadi kesalahan pada server',
      requestId: 'req-123',
    });
    await expect(readErrorMessage(res, 'Gagal')).resolves.toBe(
      'Terjadi kesalahan pada server (ID: req-123)',
    );
  });

  it('shows client errors as-is and joins validation lists', async () => {
    await expect(
      readErrorMessage(jsonResponse(404, { message: 'Tidak ditemukan', requestId: 'r' }), 'Gagal'),
    ).resolves.toBe('Tidak ditemukan');
    await expect(
      readErrorMessage(jsonResponse(400, { message: ['email tidak valid', 'nama wajib'] }), 'Gagal'),
    ).resolves.toBe('email tidak valid, nama wajib');
  });
});
