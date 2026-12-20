/** Builds a JSON Response for fetch mocks. */
export function jsonResponse(status: number, body: unknown = {}): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

export function authBody(token: string, expiresIn: number = 900) {
  return {
    accessToken: token,
    expiresIn,
    user: {
      id: 'u1',
      email: 'admin@example.com',
      name: 'Admin',
      role: 'ADMIN',
      emailVerifiedAt: null,
      createdAt: '2026-01-01T00:00:00.000Z',
      updatedAt: '2026-01-01T00:00:00.000Z',
    },
  };
}
