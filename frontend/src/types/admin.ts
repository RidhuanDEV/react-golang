import type { ApiSchemas } from './api.js';
import type { PaginationMeta } from './api.js';

export type UserStatusFilter = 'active' | 'deleted' | 'all';

export type AdminUser = ApiSchemas['AdminUserResponse'];

// template-example:start
export type DeletedBeritaItem = ApiSchemas['DeletedBeritaItemResponse'];
// template-example:end

export type AuditLogEntry = ApiSchemas['AuditLogResponse'];
export type AuditAction = AuditLogEntry['action'];

export interface Paginated<T> {
  data: T[];
  meta: PaginationMeta;
}

export type AdminResult<T> = { success: true; data: T } | { success: false; message: string };
