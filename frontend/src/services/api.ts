import type {
  BeritaItem,
  CreateBeritaInput,
  CreateBeritaResult,
  DeleteBeritaResult,
  FetchBeritaResult,
  QueryBeritaParams,
  RawBeritaResponseItem,
  RawPaginatedResponse,
  UpdateBeritaInput,
  UpdateBeritaResult,
} from '../types/berita.js';
import { INITIAL_MOCK_BERITA } from '../constants/mock-data.js';
import { calculateReadingTime } from '../utils/reading-time.js';
import { getCategoryImageUrl } from '../utils/media.js';
import { authFetch } from './auth.js';
import { readErrorMessage } from './http.js';

const mockStore: BeritaItem[] = [...INITIAL_MOCK_BERITA];

function mapRawItemToBerita(raw: RawBeritaResponseItem): BeritaItem {
  return {
    id: raw.id,
    title: raw.title,
    slug: raw.slug,
    content: raw.content,
    category: raw.category,
    isPublished: raw.isPublished,
    createdAt: raw.createdAt,
    updatedAt: raw.updatedAt,
    author: {
      id: raw.author?.id || 'unknown',
      name: raw.author?.name || 'Anonim',
    },
    imageUrl: getCategoryImageUrl(raw.category),
    readTimeMinutes: calculateReadingTime(raw.content),
  };
}

export async function fetchBeritaList(
  params: QueryBeritaParams = {},
): Promise<FetchBeritaResult> {
  const queryParams: URLSearchParams = new URLSearchParams();

  if (params.page !== undefined) {
    queryParams.set('page', params.page.toString());
  }
  if (params.limit !== undefined) {
    queryParams.set('limit', params.limit.toString());
  }
  if (params.search && params.search.trim().length > 0) {
    queryParams.set('search', params.search.trim());
  }
  if (params.category && params.category !== 'Semua') {
    queryParams.set('category', params.category);
  }
  if (params.isPublished !== undefined) {
    queryParams.set('isPublished', params.isPublished.toString());
  }

  const endpoint: string = `/api/berita?${queryParams.toString()}`;

  try {
    // With a session the author also sees their own drafts; an expired session
    // silently falls back to the public list.
    const res: Response = await authFetch(
      endpoint,
      { headers: { Accept: 'application/json' } },
      { anonymousFallback: true },
    );

    if (res.ok) {
      const rawData: RawPaginatedResponse = await res.json();
      // An empty result from a live backend is a real answer (e.g. no search
      // match), not a reason to show mock data.
      return {
        response: {
          data: rawData.data.map(mapRawItemToBerita),
          meta: rawData.meta,
        },
        isLiveBackend: true,
      };
    }

    // Backend reachable but returned an error: report an empty live result.
    return {
      response: {
        data: [],
        meta: { total: 0, page: params.page ?? 1, limit: params.limit ?? 6, totalPages: 0 },
      },
      isLiveBackend: true,
    };
  } catch {
    // Backend offline / disconnected, lanjut ke fallback mock
  }

  // Graceful Fallback Mock Data
  let filtered: BeritaItem[] = [...mockStore];

  if (params.category && params.category !== 'Semua') {
    filtered = filtered.filter((item: BeritaItem) => item.category === params.category);
  }

  if (params.search && params.search.trim().length > 0) {
    const keyword: string = params.search.trim().toLowerCase();
    filtered = filtered.filter(
      (item: BeritaItem) =>
        item.title.toLowerCase().includes(keyword) ||
        item.content.toLowerCase().includes(keyword),
    );
  }

  const page: number = params.page && params.page > 0 ? params.page : 1;
  const limit: number = params.limit && params.limit > 0 ? params.limit : 6;
  const total: number = filtered.length;
  const totalPages: number = Math.ceil(total / limit) > 0 ? Math.ceil(total / limit) : 1;
  const startIndex: number = (page - 1) * limit;
  const paginatedData: BeritaItem[] = filtered.slice(startIndex, startIndex + limit);

  return {
    response: {
      data: paginatedData,
      meta: {
        total,
        page,
        limit,
        totalPages,
      },
    },
    isLiveBackend: false,
  };
}

export async function createBeritaApi(
  input: CreateBeritaInput,
): Promise<CreateBeritaResult> {
  const headers: Record<string, string> = { 'Content-Type': 'application/json' };

  try {
    const res: Response = await authFetch('/api/berita', {
      method: 'POST',
      headers,
      body: JSON.stringify(input),
    });

    if (res.ok) {
      const raw: RawBeritaResponseItem = await res.json();
      return {
        success: true,
        item: mapRawItemToBerita(raw),
        message: 'Berita berhasil diterbitkan ke database!',
      };
    }

    const errMsg: string = await readErrorMessage(res, 'Gagal menerbitkan berita. Pastikan sesi login aktif.');

    return {
      success: false,
      message: errMsg,
    };
  } catch {
    // Fallback mode demo lokal
    const newItem: BeritaItem = {
      id: `local-${Date.now()}`,
      title: input.title,
      slug: input.title.toLowerCase().replace(/[^a-z0-9]+/g, '-'),
      content: input.content,
      category: input.category,
      isPublished: input.isPublished,
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
      author: {
        id: 'local-author',
        name: 'Penulis Tamu',
      },
      imageUrl: getCategoryImageUrl(input.category),
      readTimeMinutes: calculateReadingTime(input.content),
    };

    mockStore.unshift(newItem);

    return {
      success: true,
      item: newItem,
      message: 'Berita berhasil ditambahkan (Mode Demo/Lokal)!',
    };
  }
}

export async function updateBeritaApi(
  id: string,
  input: UpdateBeritaInput,
): Promise<UpdateBeritaResult> {
  const headers: Record<string, string> = { 'Content-Type': 'application/json' };

  try {
    const res: Response = await authFetch(`/api/berita/${id}`, {
      method: 'PATCH',
      headers,
      body: JSON.stringify(input),
    });

    if (res.ok) {
      const raw: RawBeritaResponseItem = await res.json();
      return {
        success: true,
        item: mapRawItemToBerita(raw),
        message: 'Artikel berhasil diperbarui!',
      };
    }

    const errMsg: string = await readErrorMessage(res, 'Gagal memperbarui artikel.');

    return {
      success: false,
      message: errMsg,
    };
  } catch {
    return {
      success: false,
      message: 'Gagal terhubung ke server.',
    };
  }
}

export async function deleteBeritaApi(
  id: string,
): Promise<DeleteBeritaResult> {
  const headers: Record<string, string> = {};

  try {
    const res: Response = await authFetch(`/api/berita/${id}`, {
      method: 'DELETE',
      headers,
    });

    if (res.ok) {
      return {
        success: true,
        message: 'Artikel berhasil dihapus.',
      };
    }

    const errMsg: string = await readErrorMessage(res, 'Gagal menghapus artikel.');

    return {
      success: false,
      message: errMsg,
    };
  } catch {
    return {
      success: false,
      message: 'Gagal terhubung ke server.',
    };
  }
}
