import type { FC } from 'react';
import type { BeritaItem } from '../types/berita.js';
import { formatIndonesianDate } from '../utils/date.js';

interface HeroProps {
  featuredBerita: BeritaItem | null;
  onSelectBerita: (berita: BeritaItem) => void;
  onExploreClick: () => void;
}

export const Hero: FC<HeroProps> = ({
  featuredBerita,
  onSelectBerita,
  onExploreClick,
}) => {
  return (
    <section className="py-14 sm:py-20 relative" id="hero">
      <div className="container mx-auto px-6 flex flex-col items-center text-center gap-12">
        {/* Top Header Text */}
        <div className="max-w-3xl flex flex-col items-center gap-5">
          <div className="inline-flex items-center gap-2 py-1.5 px-4 rounded-full bg-violet-500/10 border border-violet-500/30 text-violet-200 text-xs font-semibold backdrop-blur-md">
            <span>✨</span>
            <span>Edisi Khusus Wawasan Digital 2026</span>
          </div>

          <h1 className="text-4xl sm:text-5xl md:text-6xl font-extrabold leading-tight tracking-tight text-white">
            Wawasan Terdepan,{' '}
            <span className="bg-linear-to-r from-violet-400 via-indigo-400 to-cyan-400 bg-clip-text text-transparent">
              Informasi Terpercaya
            </span>
          </h1>


          <p className="text-base sm:text-lg text-slate-400 leading-relaxed max-w-2xl">
            Platform portal berita arsitektur enterprise yang memadukan keandalan
            backend <strong className="text-white font-semibold">Go</strong>,{' '}
            <strong className="text-white font-semibold">PostgreSQL</strong>, dan antarmuka
            futuristik <strong className="text-white font-semibold">React 19 + Tailwind CSS</strong> berkonsep{' '}
            <em className="text-violet-300">Glassmorphism</em>.
          </p>

          <div className="flex flex-wrap items-center justify-center gap-6 sm:gap-8 py-3.5 px-7 mt-2 bg-white/5 border border-white/10 rounded-2xl backdrop-blur-xl">
            <div className="flex flex-col items-center gap-0.5">
              <span className="text-base font-extrabold text-white tracking-tight">100%</span>
              <span className="text-xs text-slate-500 uppercase tracking-wider">Strict TypeScript</span>
            </div>
            <div className="hidden sm:block w-px h-8 bg-white/10"></div>
            <div className="flex flex-col items-center gap-0.5">
              <span className="text-base font-extrabold text-white tracking-tight">Go 1.27</span>
              <span className="text-xs text-slate-500 uppercase tracking-wider">Modular REST API</span>
            </div>
            <div className="hidden sm:block w-px h-8 bg-white/10"></div>
            <div className="flex flex-col items-center gap-0.5">
              <span className="text-base font-extrabold text-white tracking-tight">Tailwind v4</span>
              <span className="text-xs text-slate-500 uppercase tracking-wider">Vite Compiler</span>
            </div>
          </div>
        </div>

        {/* Featured Spotlight Card */}
        {featuredBerita && (
          <div className="w-full max-w-5xl">
            <div
              className="glass-panel grid grid-cols-1 lg:grid-cols-12 gap-8 p-6 text-left rounded-3xl cursor-pointer hover:shadow-2xl hover:shadow-violet-500/20 hover:-translate-y-1 transition-all duration-300 group"
              onClick={() => onSelectBerita(featuredBerita)}
              role="button"
              tabIndex={0}
              onKeyDown={(e) => {
                if (e.key === 'Enter') onSelectBerita(featuredBerita);
              }}
              id="hero-featured-card"
            >
              {/* Image Container */}
              <div className="lg:col-span-7 relative rounded-2xl overflow-hidden min-h-65 sm:min-h-80">

                <img
                  src={featuredBerita.imageUrl}
                  alt={featuredBerita.title}
                  className="w-full h-full object-cover group-hover:scale-105 transition-transform duration-500"
                  loading="eager"
                />
                <div className="absolute inset-0 bg-linear-to-t from-glass-base/80 via-transparent to-transparent"></div>

                <div className="absolute top-4 left-4 flex items-center gap-2">
                  <span className="category-pill active">
                    {featuredBerita.category}
                  </span>
                  <span className="py-1 px-3 rounded-full text-xs font-semibold bg-glass-base/75 text-slate-100 backdrop-blur-md border border-white/15">
                    ⏱️ {featuredBerita.readTimeMinutes} menit baca
                  </span>
                </div>

              </div>

              {/* Card Body */}
              <div className="lg:col-span-5 flex flex-col justify-center gap-4 py-2">
                <div className="flex items-center gap-2 text-xs text-slate-400">
                  <span className="text-slate-300 font-medium">
                    ✍️ {featuredBerita.author.name}
                  </span>
                  <span className="text-slate-600">•</span>
                  <span>{formatIndonesianDate(featuredBerita.createdAt)}</span>
                </div>

                <h2 className="text-2xl sm:text-3xl font-bold leading-snug text-white group-hover:text-violet-300 transition-colors duration-200">
                  {featuredBerita.title}
                </h2>

                <p className="text-sm sm:text-base text-slate-400 leading-relaxed line-clamp-3">
                  {featuredBerita.content}
                </p>

                <div className="flex items-center gap-3.5 mt-2 flex-wrap">
                  <button
                    type="button"
                    className="btn-primary"
                    onClick={(e) => {
                      e.stopPropagation();
                      onSelectBerita(featuredBerita);
                    }}
                  >
                    <span>Baca Selengkapnya</span>
                    <svg
                      width="16"
                      height="16"
                      viewBox="0 0 24 24"
                      fill="none"
                      stroke="currentColor"
                      strokeWidth="2.5"
                      strokeLinecap="round"
                      strokeLinejoin="round"
                    >
                      <path d="M5 12h14M12 5l7 7-7 7"></path>
                    </svg>
                  </button>

                  <button
                    type="button"
                    className="btn-secondary"
                    onClick={(e) => {
                      e.stopPropagation();
                      onExploreClick();
                    }}
                  >
                    Jelajahi Berita Lain
                  </button>
                </div>
              </div>
            </div>
          </div>
        )}
      </div>
    </section>
  );
};
