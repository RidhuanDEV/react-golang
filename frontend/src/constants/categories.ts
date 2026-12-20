import type {
  BeritaCategory,
  BeritaFilterCategory,
} from '../types/berita.js';

export const CATEGORY_LIST: readonly BeritaFilterCategory[] = [
  'Semua',
  'Teknologi',
  'Bisnis',
  'Desain',
  'Sains',
  'Gaya Hidup',
  'Kesehatan',
];

export const CATEGORY_FORM_OPTIONS: readonly BeritaCategory[] = [
  'Teknologi',
  'Bisnis',
  'Desain',
  'Sains',
  'Gaya Hidup',
  'Kesehatan',
];

export const CATEGORY_IMAGES: Record<BeritaCategory, string> = {
  Teknologi:
    'https://images.unsplash.com/photo-1518770660439-4636190af475?auto=format&fit=crop&w=1200&q=80',
  Bisnis:
    'https://images.unsplash.com/photo-1486406146926-c627a92ad1ab?auto=format&fit=crop&w=1200&q=80',
  Desain:
    'https://images.unsplash.com/photo-1507238691740-187a5b1d37b8?auto=format&fit=crop&w=1200&q=80',
  Sains:
    'https://images.unsplash.com/photo-1507668077129-56e32842fceb?auto=format&fit=crop&w=1200&q=80',
  'Gaya Hidup':
    'https://images.unsplash.com/photo-1511988617509-a57c8a288659?auto=format&fit=crop&w=1200&q=80',
  Kesehatan:
    'https://images.unsplash.com/photo-1505751172876-fa1923c5c528?auto=format&fit=crop&w=1200&q=80',
};

export const DEFAULT_NEWS_IMAGE: string =
  'https://images.unsplash.com/photo-1495020689067-958852a7765e?auto=format&fit=crop&w=1200&q=80';
