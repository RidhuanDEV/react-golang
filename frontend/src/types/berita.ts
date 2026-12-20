import type { ApiSchemas } from './api.js';
import type { PaginationMeta } from './api.js';

export type BeritaCategory =
  | 'Teknologi'
  | 'Bisnis'
  | 'Desain'
  | 'Sains'
  | 'Gaya Hidup'
  | 'Kesehatan';

export type BeritaFilterCategory = 'Semua' | BeritaCategory;

export function isBeritaCategory(value: string): value is BeritaCategory {
  return (
    value === 'Teknologi' ||
    value === 'Bisnis' ||
    value === 'Desain' ||
    value === 'Sains' ||
    value === 'Gaya Hidup' ||
    value === 'Kesehatan'
  );
}

export type BeritaAuthorSummary = ApiSchemas['BeritaAuthorSummary'];

export interface BeritaItem {
  id: string;
  title: string;
  slug: string;
  content: string;
  category: string;
  isPublished: boolean;
  createdAt: string;
  updatedAt: string;
  author: BeritaAuthorSummary;
  imageUrl: string;
  readTimeMinutes: number;
}

export type { PaginationMeta };

export interface PaginatedBeritaResponse {
  data: BeritaItem[];
  meta: PaginationMeta;
}

export interface QueryBeritaParams {
  page?: number;
  limit?: number;
  search?: string;
  category?: string;
  isPublished?: boolean;
}

export type CreateBeritaInput = ApiSchemas['CreateBeritaRequest'] & { isPublished: boolean };

export type UpdateBeritaInput = ApiSchemas['UpdateBeritaRequest'];

export interface FetchBeritaResult {
  response: PaginatedBeritaResponse;
  isLiveBackend: boolean;
}

export interface CreateBeritaResult {
  success: boolean;
  message: string;
  item?: BeritaItem;
}

export interface UpdateBeritaResult {
  success: boolean;
  message: string;
  item?: BeritaItem;
}

export interface DeleteBeritaResult {
  success: boolean;
  message: string;
}


export type RawBeritaResponseItem = ApiSchemas['BeritaItemResponse'];

export type RawPaginatedResponse = ApiSchemas['PaginatedBeritaItemResponse'];

export type ApiStatus = 'idle' | 'loading' | 'success' | 'error';

export interface ApiState<T> {
  status: ApiStatus;
  data: T | null;
  error: string | null;
}
