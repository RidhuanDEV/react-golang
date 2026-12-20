import { useEffect, useState } from 'react';
import type { ChangeEvent, FC, FormEvent } from 'react';
import type {
  BeritaCategory,
  BeritaItem,
  UpdateBeritaInput,
  UpdateBeritaResult,
} from '../types/berita.js';
import { CATEGORY_FORM_OPTIONS } from '../constants/categories.js';
import { isBeritaCategory } from '../types/berita.js';
import { getCategoryImageUrl } from '../utils/media.js';

interface EditBeritaFormProps {
  berita: BeritaItem;
  onClose: () => void;
  onUpdate: (id: string, input: UpdateBeritaInput) => Promise<UpdateBeritaResult>;
}

const EditBeritaForm: FC<EditBeritaFormProps> = ({ berita, onClose, onUpdate }) => {
  const [title, setTitle] = useState<string>(berita.title);
  const [category, setCategory] = useState<BeritaCategory>(() =>
    isBeritaCategory(berita.category) ? berita.category : 'Teknologi',
  );
  const [content, setContent] = useState<string>(berita.content);
  const [isPublished, setIsPublished] = useState<boolean>(berita.isPublished);
  const [isSubmitting, setIsSubmitting] = useState<boolean>(false);
  const [alertMessage, setAlertMessage] = useState<string | null>(null);
  const [alertType, setAlertType] = useState<'success' | 'error'>('success');

  const handleCategoryChange = (e: ChangeEvent<HTMLSelectElement>): void => {
    const val: string = e.target.value;
    if (isBeritaCategory(val)) {
      setCategory(val);
    }
  };

  const handleSubmit = async (e: FormEvent): Promise<void> => {
    e.preventDefault();
    setAlertMessage(null);

    if (title.trim().length < 5) {
      setAlertType('error');
      setAlertMessage('Judul artikel minimal 5 karakter.');
      return;
    }

    if (content.trim().length < 20) {
      setAlertType('error');
      setAlertMessage('Konten artikel minimal 20 karakter.');
      return;
    }

    setIsSubmitting(true);

    const input: UpdateBeritaInput = {
      title: title.trim(),
      category,
      content: content.trim(),
      isPublished,
    };

    const res: UpdateBeritaResult = await onUpdate(berita.id, input);

    if (res.success) {
      setAlertType('success');
      setAlertMessage(res.message);
      setTimeout(() => {
        setIsSubmitting(false);
        onClose();
      }, 700);
    } else {
      setAlertType('error');
      setAlertMessage(res.message);
      setIsSubmitting(false);
    }
  };

  return (
    <div
      className="w-full max-w-xl bg-glass-surface/90 backdrop-blur-3xl border border-white/20 rounded-3xl p-6 sm:p-8 relative shadow-2xl shadow-black/80 my-auto"
      onClick={(e) => e.stopPropagation()}
    >
      {/* Header */}
      <div className="flex items-start justify-between mb-6">
        <div className="flex flex-col gap-1">
          <h3 className="text-2xl font-extrabold text-white tracking-tight">
            Edit Artikel Warta
          </h3>
          <p className="text-xs text-slate-400">
            Perbarui judul, kategori, atau isi konten warta Anda.
          </p>
        </div>
        <button
          type="button"
          className="w-8 h-8 rounded-full bg-white/5 border border-white/10 text-slate-400 flex items-center justify-center hover:bg-rose-500/80 hover:text-white transition-all cursor-pointer"
          onClick={onClose}
          aria-label="Tutup modal"
        >
          ✕
        </button>
      </div>

      {/* Feedback Alert */}
      {alertMessage && (
        <div
          className={`p-3.5 mb-5 rounded-xl text-xs font-semibold flex items-center gap-2.5 border ${
            alertType === 'success'
              ? 'bg-emerald-500/10 border-emerald-500/30 text-emerald-300'
              : 'bg-rose-500/10 border-rose-500/30 text-rose-300'
          }`}
        >
          <span>{alertType === 'success' ? '✅' : '⚠️'}</span>
          <span>{alertMessage}</span>
        </div>
      )}

      <form onSubmit={handleSubmit} className="flex flex-col gap-4">
        <div className="flex flex-col gap-1.5">
          <label
            htmlFor="edit-title"
            className="text-xs font-semibold text-slate-400 uppercase tracking-wider"
          >
            Judul Artikel
          </label>
          <input
            id="edit-title"
            type="text"
            className="py-3 px-4 rounded-xl bg-white/5 border border-white/15 text-white placeholder:text-slate-500 outline-none focus:border-violet-500 focus:ring-2 focus:ring-violet-500/25 transition-all text-sm"
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            disabled={isSubmitting}
            required
          />
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div className="flex flex-col gap-1.5">
            <label
              htmlFor="edit-category"
              className="text-xs font-semibold text-slate-400 uppercase tracking-wider"
            >
              Kategori
            </label>
            <select
              id="edit-category"
              className="font-sans text-sm py-3 px-4 rounded-xl bg-white/5 border border-white/15 text-white outline-none focus:border-violet-500 focus:ring-2 focus:ring-violet-500/25 transition-all"
              value={category}
              onChange={handleCategoryChange}
              disabled={isSubmitting}
            >
              {CATEGORY_FORM_OPTIONS.map((cat: BeritaCategory) => (
                <option key={cat} value={cat}>
                  {cat}
                </option>
              ))}
            </select>
          </div>

          <div className="flex items-center pt-2 sm:pt-6">
            <label className="flex items-center gap-2.5 cursor-pointer text-xs sm:text-sm text-slate-300 select-none">
              <input
                type="checkbox"
                className="w-4 h-4 rounded text-violet-600 bg-white/5 border-white/20 focus:ring-violet-500 cursor-pointer"
                checked={isPublished}
                onChange={(e) => setIsPublished(e.target.checked)}
                disabled={isSubmitting}
              />
              <span>Publikasikan Langsung</span>
            </label>
          </div>
        </div>

        <div className="flex flex-col gap-1.5">
          <label
            htmlFor="edit-content"
            className="text-xs font-semibold text-slate-400 uppercase tracking-wider"
          >
            Konten / Isi Artikel
          </label>
          <textarea
            id="edit-content"
            rows={5}
            className="py-3 px-4 rounded-xl bg-white/5 border border-white/15 text-white placeholder:text-slate-500 outline-none focus:border-violet-500 focus:ring-2 focus:ring-violet-500/25 transition-all text-sm leading-relaxed resize-y"
            value={content}
            onChange={(e) => setContent(e.target.value)}
            disabled={isSubmitting}
            required
          ></textarea>
        </div>

        {/* Banner Preview */}
        <div className="flex items-center gap-3 p-3 rounded-2xl bg-white/5 border border-white/10">
          <img
            src={getCategoryImageUrl(category)}
            alt={category}
            className="w-14 h-14 rounded-xl object-cover"
          />
          <div className="flex flex-col">
            <span className="text-xs font-bold text-white">Cover Unsplash Otomatis</span>
            <span className="text-xs text-slate-400">
              Gambar banner disesuaikan dengan kategori ({category}).
            </span>
          </div>
        </div>

        <div className="flex items-center justify-end gap-3 mt-2">
          <button
            type="button"
            className="py-2.5 px-5 rounded-xl text-xs font-semibold text-slate-300 hover:bg-white/10 transition-all cursor-pointer"
            onClick={onClose}
            disabled={isSubmitting}
          >
            Batal
          </button>
          <button
            type="submit"
            className="py-2.5 px-6 rounded-xl font-bold text-xs text-white bg-linear-to-r from-violet-600 via-indigo-600 to-blue-600 hover:brightness-110 shadow-lg shadow-indigo-500/30 transition-all cursor-pointer disabled:opacity-50"
            disabled={isSubmitting}
          >
            {isSubmitting ? 'Menyimpan...' : 'Simpan Perubahan'}
          </button>
        </div>
      </form>
    </div>
  );
};

interface EditBeritaModalProps {
  berita: BeritaItem | null;
  isOpen: boolean;
  onClose: () => void;
  onUpdate: (id: string, input: UpdateBeritaInput) => Promise<UpdateBeritaResult>;
}

export const EditBeritaModal: FC<EditBeritaModalProps> = ({
  berita,
  isOpen,
  onClose,
  onUpdate,
}) => {
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent): void => {
      if (e.key === 'Escape' && isOpen) {
        onClose();
      }
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [isOpen, onClose]);

  if (!isOpen || !berita) {
    return null;
  }

  return (
    <div
      className="fixed inset-0 z-100 bg-glass-backdrop/80 backdrop-blur-2xl flex items-center justify-center p-4 sm:p-6 overflow-y-auto"
      onClick={onClose}
      role="dialog"
      aria-modal="true"
      id="edit-berita-modal"
    >
      <EditBeritaForm
        key={berita.id}
        berita={berita}
        onClose={onClose}
        onUpdate={onUpdate}
      />
    </div>
  );
};
