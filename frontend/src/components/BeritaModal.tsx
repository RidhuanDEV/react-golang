import { useEffect } from 'react';
import type { FC } from 'react';
import type { BeritaItem } from '../types/berita.js';
import { formatIndonesianDate } from '../utils/date.js';

interface BeritaModalProps {
  berita: BeritaItem | null;
  onClose: () => void;
}

export const BeritaModal: FC<BeritaModalProps> = ({ berita, onClose }) => {
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent): void => {
      if (e.key === 'Escape') {
        onClose();
      }
    };

    if (berita !== null) {
      document.body.style.overflow = 'hidden';
      window.addEventListener('keydown', handleKeyDown);
    }

    return () => {
      document.body.style.overflow = 'auto';
      window.removeEventListener('keydown', handleKeyDown);
    };
  }, [berita, onClose]);

  if (berita === null) {
    return null;
  }

  return (
    <div
      className="fixed inset-0 z-100 bg-glass-backdrop/80 backdrop-blur-2xl flex items-center justify-center p-4 sm:p-6 overflow-y-auto"
      onClick={onClose}

      role="dialog"
      aria-modal="true"
      id="berita-detail-modal"
    >
      <div
        className="w-full max-w-3xl bg-glass-surface/90 backdrop-blur-3xl border border-white/20 rounded-3xl overflow-hidden relative shadow-2xl shadow-black/80 my-auto"
        onClick={(e) => e.stopPropagation()}
      >
        {/* Modal Close Button */}
        <button
          type="button"
          className="absolute top-4 right-4 z-10 w-9 h-9 rounded-full bg-glass-base/80 border border-white/20 text-white flex items-center justify-center cursor-pointer hover:bg-rose-500/80 hover:border-rose-500 hover:rotate-90 transition-all duration-200"
          onClick={onClose}
          aria-label="Tutup modal"
          id="modal-close-btn"
        >
          ✕
        </button>

        {/* Modal Hero Banner */}
        <div className="relative h-60 sm:h-72 overflow-hidden">
          <img
            src={berita.imageUrl}
            alt={berita.title}
            className="w-full h-full object-cover"
          />
          <div className="absolute inset-0 bg-linear-to-t from-glass-surface via-transparent to-transparent"></div>

          <div className="absolute bottom-4 left-6 flex items-center gap-3">
            <span className="category-pill active">{berita.category}</span>
            <span className="py-1 px-3 rounded-full text-xs font-semibold bg-glass-base/75 text-slate-100 backdrop-blur-md border border-white/15">
              ⏱️ {berita.readTimeMinutes} menit waktu baca
            </span>
          </div>
        </div>


        {/* Modal Body */}
        <div className="p-6 sm:p-8 flex flex-col gap-6">
          <div className="flex flex-col sm:flex-row sm:items-center justify-between pb-5 border-b border-white/10 gap-4">
            <div className="flex items-center gap-3">
              <div className="w-11 h-11 rounded-xl bg-linear-to-br from-violet-500 to-indigo-600 text-white font-extrabold text-sm flex items-center justify-center border border-white/30 shadow-md">

                {berita.author.name.slice(0, 2).toUpperCase()}
              </div>
              <div className="flex flex-col">
                <span className="font-bold text-sm sm:text-base text-white">
                  {berita.author.name}
                </span>
                <span className="text-xs text-slate-500">Penulis</span>
              </div>
            </div>

            <div className="flex flex-col sm:items-end">
              <span className="text-xs font-semibold text-slate-500 uppercase tracking-wider">
                Diterbitkan pada
              </span>

              <span className="text-xs sm:text-sm font-semibold text-slate-300">
                {formatIndonesianDate(berita.createdAt)}
              </span>
            </div>
          </div>

          <h2 className="text-2xl sm:text-3xl font-extrabold leading-snug text-white">
            {berita.title}
          </h2>

          <div className="flex flex-col gap-4 text-base sm:text-lg leading-relaxed text-slate-300">
            <p>{berita.content}</p>
            <p className="text-sm sm:text-base text-slate-400">
              Artikel ini dikurasi secara eksklusif untuk mendokumentasikan
              perkembangan terkini seputar {berita.category.toLowerCase()}.
              Dengan arsitektur terisolasi, data disajikan secara instan melalui
              kombinasi query indexing PostgreSQL dan respons terformat rapi dari Go REST API.
            </p>
          </div>

          <div className="flex flex-col sm:flex-row sm:items-center justify-between pt-5 border-t border-white/10 gap-4">
            <div className="flex items-center gap-2 text-xs">
              <span className="text-slate-500">Slug URL:</span>
              <code className="py-1 px-2.5 rounded-lg bg-white/5 border border-white/10 text-cyan-400 font-mono text-xs">
                /berita/{berita.slug}
              </code>
            </div>


            <button type="button" className="btn-primary" onClick={onClose}>
              Selesai Membaca
            </button>
          </div>
        </div>
      </div>
    </div>
  );
};
