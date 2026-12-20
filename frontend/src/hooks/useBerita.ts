import { useState, useEffect } from 'react';
import type {
  BeritaFilterCategory,
  BeritaItem,
  FetchBeritaResult,
  PaginationMeta,
} from '../types/berita.js';
import { fetchBeritaList } from '../services/api.js';
import { useDebounce } from './useDebounce.js';

interface UseBeritaOptions {
  /** Refetch when this changes (e.g. login/logout reveals or hides own drafts). */
  sessionKey?: string;
  initialPage?: number;
  initialLimit?: number;
  initialCategory?: BeritaFilterCategory;
}

interface UseBeritaReturn {
  beritaList: BeritaItem[];
  meta: PaginationMeta;
  selectedCategory: BeritaFilterCategory;
  searchKeyword: string;
  isLoading: boolean;
  isLiveBackend: boolean;
  setCategory: (category: BeritaFilterCategory) => void;
  setSearchKeyword: (keyword: string) => void;
  setPage: (page: number) => void;
  reload: () => void;
}

export function useBerita(options?: UseBeritaOptions): UseBeritaReturn {
  const initialPage: number = options?.initialPage ?? 1;
  const initialLimit: number = options?.initialLimit ?? 6;
  const initialCategory: BeritaFilterCategory = options?.initialCategory ?? 'Semua';
  const sessionKey: string = options?.sessionKey ?? 'anonymous';

  const [beritaList, setBeritaList] = useState<BeritaItem[]>([]);
  const [meta, setMeta] = useState<PaginationMeta>({
    total: 0,
    page: initialPage,
    limit: initialLimit,
    totalPages: 1,
  });
  const [selectedCategory, setSelectedCategory] = useState<BeritaFilterCategory>(initialCategory);
  const [searchKeyword, setSearchKeyword] = useState<string>('');
  const [page, setPage] = useState<number>(initialPage);
  const [isLoading, setIsLoading] = useState<boolean>(true);
  const [isLiveBackend, setIsLiveBackend] = useState<boolean>(false);

  const debouncedSearch: string = useDebounce<string>(searchKeyword, 300);

  const [reloadTrigger, setReloadTrigger] = useState<number>(0);

  useEffect(() => {
    let isCancelled: boolean = false;

    fetchBeritaList({
      page,
      limit: initialLimit,
      category: selectedCategory !== 'Semua' ? selectedCategory : undefined,
      search: debouncedSearch.trim().length > 0 ? debouncedSearch : undefined,
    })
      .then((result: FetchBeritaResult) => {
        if (!isCancelled) {
          setBeritaList(result.response.data);
          setMeta(result.response.meta);
          setIsLiveBackend(result.isLiveBackend);
          setIsLoading(false);
        }
      })
      .catch(() => {
        if (!isCancelled) {
          setIsLoading(false);
        }
      });

    return () => {
      isCancelled = true;
    };
  }, [sessionKey, page, initialLimit, selectedCategory, debouncedSearch, reloadTrigger]);

  const handleCategoryChange = (newCategory: BeritaFilterCategory): void => {
    setIsLoading(true);
    setSelectedCategory(newCategory);
    setPage(1);
  };

  const handleSearchChange = (newKeyword: string): void => {
    setIsLoading(true);
    setSearchKeyword(newKeyword);
    setPage(1);
  };

  const handlePageChange = (newPage: number): void => {
    setIsLoading(true);
    setPage(newPage);
  };

  const reload = (): void => {
    setIsLoading(true);
    setReloadTrigger((prev: number) => prev + 1);
  };

  return {
    beritaList,
    meta,
    selectedCategory,
    searchKeyword,
    isLoading,
    isLiveBackend,
    setCategory: handleCategoryChange,
    setSearchKeyword: handleSearchChange,
    setPage: handlePageChange,
    reload,
  };
}
