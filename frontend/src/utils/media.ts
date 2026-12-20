import {
  CATEGORY_IMAGES,
  DEFAULT_NEWS_IMAGE,
} from '../constants/categories.js';
import { isBeritaCategory } from '../types/berita.js';

export function getCategoryImageUrl(category: string): string {
  if (isBeritaCategory(category)) {
    return CATEGORY_IMAGES[category];
  }
  return DEFAULT_NEWS_IMAGE;
}
