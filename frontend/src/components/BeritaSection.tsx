import type { FC, ChangeEvent } from 'react';
import type {
  BeritaFilterCategory,
  BeritaItem,
  PaginationMeta,
} from '../types/berita.js';
import { formatIndonesianDate } from '../utils/date.js';
import { CATEGORY_LIST } from '../constants/categories.js';


interface BeritaSectionProps {
  beritaList: BeritaItem[];
  meta: PaginationMeta;
  selectedCategory: BeritaFilterCategory;
  searchKeyword: string;
  isLoading: boolean;
  onSelectCategory: (category: BeritaFilterCategory) => void;
  onSearchChange: (keyword: string) => void;
  onPageChange: (page: number) => void;
  onSelectBerita: (berita: BeritaItem) => void;
}

export const BeritaSection: FC<BeritaSectionProps> = ({
  beritaList,
  meta,
  selectedCategory,
  searchKeyword,
  isLoading,
  onSelectCategory,
  onSearchChange,
  onPageChange,
  onSelectBerita,
}) => {
  const handleInputChange = (e: ChangeEvent<HTMLInputElement>): void => {
    onSearchChange(e.target.value);
  };

  const handleClearSearch = (): void => {
    onSearchChange('');
  };

  return (
    <section className="py-14 sm:py-20" id="berita-section">
      <div className="container mx-auto px-6">
        {/* Section Header */}
        <div className="flex flex-col md:flex-row md:items-end justify-between mb-8 gap-6">
          <div className="max-w-xl">
            <div className="inline-flex items-center gap-2 py-1 px-3 rounded-full bg-cyan-500/10 border border-cyan-500/30 text-cyan-300 text-xs font-semibold mb-3">
              <span>📚</span>
              <span>Koleksi Eksklusif</span>
            </div>
            <h2 className="text-3xl sm:text-4xl font-extrabold tracking-tight text-white mb-2">
              Koleksi Warta & Analisis
            </h2>
            <p className="text-slate-400 text-sm sm:text-base">
              Eksplorasi wawasan mendalam dari jurnalis dan insinyur teknologi terkemuka.
            </p>
          </div>

          {/* Search Bar Input */}
          <div
            className="glass-panel flex items-center gap-3 px-4 py-2.5 w-full md:w-88 rounded-full bg-white/5 border border-white/15 focus-within:border-violet-500/80 focus-within:ring-2 focus-within:ring-violet-500/20 transition-all"
            id="search-container"
          >
            <svg
              className="text-slate-400 shrink-0"
              width="18"
              height="18"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="2.2"
              strokeLinecap="round"
              strokeLinejoin="round"
            >
              <circle cx="11" cy="11" r="8"></circle>
              <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
            </svg>
            <input
              type="text"
              className="w-full bg-transparent border-none outline-none text-white text-sm placeholder:text-slate-500 font-sans"
              placeholder="Cari judul atau topik warta..."
              value={searchKeyword}
              onChange={handleInputChange}
              id="search-input"
            />
            {searchKeyword.length > 0 && (
              <button
                type="button"
                className="w-5 h-5 rounded-full bg-white/10 hover:bg-white/20 text-slate-400 hover:text-white flex items-center justify-center text-xs transition-colors cursor-pointer border-none"
                onClick={handleClearSearch}
                title="Hapus pencarian"
              >
                ✕
              </button>
            )}
          </div>
        </div>

        {/* Category Filter Pills */}
        <div
          className="flex items-center gap-2.5 overflow-x-auto pb-4 mb-10 no-scrollbar"
          id="categories-filter"
        >
          {CATEGORY_LIST.map((category: BeritaFilterCategory) => {
            const isActive: boolean = selectedCategory === category;

            return (
              <button
                key={category}
                type="button"
                className={`px-4 py-2 rounded-full text-xs sm:text-sm font-bold whitespace-nowrap transition-all duration-200 cursor-pointer ${
                  isActive
                    ? 'bg-linear-to-r from-violet-600 via-indigo-600 to-blue-600 text-white shadow-lg shadow-violet-500/30 border border-white/25 scale-105'
                    : 'bg-white/5 text-slate-400 hover:text-white hover:bg-white/10 border border-white/10'
                }`}
                onClick={() => onSelectCategory(category)}
              >
                {category === 'Semua' ? '🌟 Semua Warta' : category}
              </button>
            );
          })}
        </div>

        {/* Articles Grid */}
        {isLoading ? (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-7">
            {[1, 2, 3, 4, 5, 6].map((num: number) => (
              <div
                key={num}
                className="glass-panel rounded-3xl overflow-hidden flex flex-col h-95 animate-pulse"
              >
                <div className="h-48 bg-white/5"></div>
                <div className="p-5 flex flex-col gap-3">
                  <div className="h-3 w-1/3 bg-white/5 rounded"></div>
                  <div className="h-5 w-4/5 bg-white/5 rounded"></div>
                  <div className="h-3 w-full bg-white/5 rounded"></div>
                  <div className="h-3 w-2/3 bg-white/5 rounded"></div>
                </div>
              </div>
            ))}
          </div>
        ) : beritaList.length === 0 ? (
          <div
            className="glass-panel flex flex-col items-center justify-center p-12 text-center gap-3 rounded-3xl my-8 border border-white/15"
            id="empty-state"
          >
            <div className="text-4xl mb-1">🔍</div>
            <h3 className="text-xl font-bold text-white">Tidak Ada Warta Ditemukan</h3>
            <p className="text-sm text-slate-400 max-w-md">
              Tidak ditemukan artikel yang sesuai dengan kriteria kata kunci &quot;
              <strong className="text-white">{searchKeyword}</strong>&quot; pada kategori{' '}
              <strong className="text-white">{selectedCategory}</strong>.
            </p>
            <button
              type="button"
              className="btn-secondary mt-3"
              onClick={() => {
                onSearchChange('');
                onSelectCategory('Semua');
              }}
            >
              Reset Filter & Pencarian
            </button>
          </div>
        ) : (
          <div
            className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-7"
            id="berita-grid"
          >
            {beritaList.map((item: BeritaItem) => (
              <article
                key={item.id}
                className="glass-panel flex flex-col rounded-3xl overflow-hidden cursor-pointer hover:-translate-y-1.5 hover:shadow-2xl hover:shadow-violet-500/15 transition-all duration-300 group"
                onClick={() => onSelectBerita(item)}
                role="button"
                tabIndex={0}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') onSelectBerita(item);
                }}
              >
                {/* Card Image Banner */}
                <div className="relative h-48 sm:h-52 overflow-hidden">
                  <img
                    src={item.imageUrl}
                    alt={item.title}
                    className="w-full h-full object-cover group-hover:scale-105 transition-transform duration-500"
                    loading="lazy"
                  />
                  <div className="absolute top-3 left-3">
                    <span className="category-pill active">{item.category}</span>
                  </div>
                  <div className="absolute bottom-3 right-3 py-1 px-2.5 rounded-full text-xs font-semibold bg-glass-base/80 text-slate-100 backdrop-blur-md border border-white/10">
                    ⏱️ {item.readTimeMinutes} mnt
                  </div>
                </div>

                {/* Card Content */}
                <div className="flex flex-col flex-1 p-5 gap-3">
                  <div className="flex items-center gap-2 text-xs text-slate-500">
                    <span>{formatIndonesianDate(item.createdAt)}</span>
                    <span>•</span>
                    <span className="text-slate-400 font-medium">
                      {item.author.name}
                    </span>
                  </div>

                  <h3
                    className="text-base sm:text-lg font-bold leading-snug text-white group-hover:text-violet-300 transition-colors line-clamp-2"
                    title={item.title}
                  >
                    {item.title}
                  </h3>

                  <p className="text-xs sm:text-sm text-slate-400 leading-relaxed line-clamp-3 flex-1">
                    {item.content}
                  </p>

                  <div className="pt-3 border-t border-white/10 mt-2">
                    <span className="inline-flex items-center gap-1.5 text-xs font-bold text-cyan-400 group-hover:text-cyan-300 group-hover:gap-2.5 transition-all">
                      <span>Baca Warta Lengkap</span>
                      <svg
                        className="group-hover:translate-x-1 transition-transform"
                        width="14"
                        height="14"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        strokeWidth="2.2"
                        strokeLinecap="round"
                        strokeLinejoin="round"
                      >
                        <path d="M5 12h14M12 5l7 7-7 7"></path>
                      </svg>
                    </span>
                  </div>
                </div>
              </article>
            ))}
          </div>
        )}

        {/* Pagination Controls */}
        {meta.totalPages > 1 && (
          <div
            className="flex items-center justify-center gap-4 mt-12 flex-wrap"
            id="pagination-controls"
          >
            <button
              type="button"
              className="px-4 py-2 rounded-xl text-xs sm:text-sm font-semibold text-slate-200 bg-white/5 border border-white/10 hover:bg-white/10 disabled:opacity-40 disabled:cursor-not-allowed transition-all cursor-pointer"
              disabled={meta.page <= 1}
              onClick={() => onPageChange(meta.page - 1)}
            >
              ← Sebelumnya
            </button>

            <span className="text-xs sm:text-sm text-slate-400">
              Halaman <strong className="text-white">{meta.page}</strong> dari{' '}
              <strong className="text-white">{meta.totalPages}</strong> (Total{' '}
              {meta.total} artikel)
            </span>

            <button
              type="button"
              className="px-4 py-2 rounded-xl text-xs sm:text-sm font-semibold text-slate-200 bg-white/5 border border-white/10 hover:bg-white/10 disabled:opacity-40 disabled:cursor-not-allowed transition-all cursor-pointer"
              disabled={meta.page >= meta.totalPages}
              onClick={() => onPageChange(meta.page + 1)}
            >
              Selanjutnya →
            </button>
          </div>
        )}
      </div>
    </section>
  );
};
