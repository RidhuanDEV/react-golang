import type { ApiSchemas } from './api.js';

export type RawUserProfile = ApiSchemas['UserProfileResponse'];
export type RawAuthResponse = ApiSchemas['AuthSuccessResponse'];
export type AuthUser = RawUserProfile;
export type LoginCredentials = ApiSchemas['LoginRequest'];
export type RegisterCredentials = ApiSchemas['RegisterRequest'];

export interface AuthResult {
  success: boolean;
  user?: AuthUser;
  token?: string;
  message?: string;
}
