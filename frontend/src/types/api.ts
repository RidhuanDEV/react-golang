/**
 * API payload types, generated from the backend OpenAPI spec.
 * Regenerate after a backend API change:
 *   cd backend && npm run openapi:export
 *   cd frontend && npm run api:types
 * CI fails when either generated file is out of date.
 */
import type { components } from './api.gen.js';

export type ApiSchemas = components['schemas'];

export type PaginationMeta = ApiSchemas['PaginationMetaResponse'];
