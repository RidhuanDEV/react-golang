import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import type { AdminUser } from '../types/admin.js';
import type { AuthUser } from '../types/auth.js';
import { AdminModal } from './AdminModal.js';

// template-example:start
const emptyPage = { data: [], meta: { total: 0, page: 1, limit: 10, totalPages: 0 } };
// template-example:end

const admin: AuthUser = {
  id: 'admin-1',
  email: 'admin@example.com',
  name: 'Admin Satu',
  role: 'ADMIN',
  emailVerifiedAt: null,
  createdAt: '2026-01-01T00:00:00.000Z',
  updatedAt: '2026-01-01T00:00:00.000Z',
};

const otherUser: AdminUser = {
  ...admin,
  id: 'user-2',
  email: 'editor@example.com',
  name: 'Editor Dua',
  role: 'USER',
  deletedAt: null,
};

vi.mock('../services/admin.js', () => ({
  // template-example:start
  fetchDeletedBerita: vi.fn(async () => ({ success: true, data: emptyPage })),
  restoreBerita: vi.fn(),
  // template-example:end
  fetchUsers: vi.fn(async () => ({
    success: true,
    data: {
      data: [{ ...admin, deletedAt: null }, otherUser],
      meta: { total: 2, page: 1, limit: 10, totalPages: 1 },
    },
  })),
  deleteUser: vi.fn(),
  restoreUser: vi.fn(),
}));

describe('AdminModal user management', () => {
  it('never lets an admin deactivate their own account', async () => {
    render(<AdminModal isOpen onClose={vi.fn()} currentUser={admin} onDataChanged={vi.fn()} />);

    await userEvent.click(screen.getByRole('button', { name: /Pengguna/ }));
    const deactivateButtons: HTMLElement[] = await screen.findAllByRole('button', {
      name: /Nonaktifkan/,
    });

    // Rows follow the API order: the admin first, then the other user.
    expect(deactivateButtons).toHaveLength(2);
    expect(deactivateButtons[0]).toBeDisabled();
    expect(deactivateButtons[1]).toBeEnabled();
  });
});
