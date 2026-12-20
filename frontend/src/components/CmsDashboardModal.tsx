import { useEffect, useState } from 'react';
import type { ChangeEvent, FC, FormEvent } from 'react';
import type { AuthUser } from '../types/auth.js';
import type {
  BeritaCategory,
  BeritaItem,
  CreateBeritaInput,
  CreateBeritaResult,
  DeleteBeritaResult,
  UpdateBeritaInput,
  UpdateBeritaResult,
} from '../types/berita.js';
import { CATEGORY_FORM_OPTIONS } from '../constants/categories.js';
import { isBeritaCategory } from '../types/berita.js';
import { getCategoryImageUrl } from '../utils/media.js';
import { formatIndonesianDate } from '../utils/date.js';


interface CmsDashboardModalProps {
  isOpen: boolean;
  onClose: () => void;
  user: AuthUser | null;
  beritaList: BeritaItem[];
  onCreateBerita: (input: CreateBeritaInput) => Promise<CreateBeritaResult>;
  onUpdateBerita: (id: string, input: UpdateBeritaInput) => Promise<UpdateBeritaResult>;
  onDeleteBerita: (id: string) => Promise<DeleteBeritaResult>;
  onOpenEditModal: (berita: BeritaItem) => void;
  onLogout: () => void;
}

export const CmsDashboardModal: FC<CmsDashboardModalProps> = ({
  isOpen,
  onClose,
  user,
  beritaList,
  onCreateBerita,
  onUpdateBerita,
  onDeleteBerita,
  onOpenEditModal,
  onLogout,
}) => {
  const [activeTab, setActiveTab] = useState<'manage' | 'create'>('manage');

  // Create form state
  const [title, setTitle] = useState<string>('');
  const [category, setCategory] = useState<BeritaCategory>('Teknologi');
  const [content, setContent] = useState<string>('');
  const [isPublished, setIsPublished] = useState<boolean>(true);
  const [isSubmitting, setIsSubmitting] = useState<boolean>(false);
  const [alertMessage, setAlertMessage] = useState<string | null>(null);
  const [alertType, setAlertType] = useState<'success' | 'error'>('success');
  const [deletingId, setDeletingId] = useState<string | null>(null);

  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent): void => {
      if (e.key === 'Escape' && isOpen) {
        onClose();
      }
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [isOpen, onClose]);

  if (!isOpen || !user) {
    return null;
  }

  const handleCategoryChange = (e: ChangeEvent<HTMLSelectElement>): void => {
    const val: string = e.target.value;
    if (isBeritaCategory(val)) {
      setCategory(val);
    }
  };

  const handleCreateSubmit = async (e: FormEvent): Promise<void> => {
    e.preventDefault();
    setAlertMessage(null);

    if (title.trim().length < 5) {
      setAlertType('error');
      setAlertMessage('Judul warta minimal 5 karakter.');
      return;
    }

    if (content.trim().length < 20) {
      setAlertType('error');
      setAlertMessage('Konten warta minimal 20 karakter.');
      return;
    }

    setIsSubmitting(true);

    const input: CreateBeritaInput = {
      title: title.trim(),
      category,
      content: content.trim(),
      isPublished,
    };

    const res: CreateBeritaResult = await onCreateBerita(input);

    if (res.success) {
      setAlertType('success');
      setAlertMessage(res.message);
      setTitle('');
      setContent('');
      setTimeout(() => {
        setIsSubmitting(false);
        setActiveTab('manage');
        setAlertMessage(null);
      }, 900);
    } else {
      setAlertType('error');
      setAlertMessage(res.message);
      setIsSubmitting(false);
    }
  };

  const handleDelete = async (id: string, itemTitle: string): Promise<void> => {
    const confirmed: boolean = window.confirm(
      `Apakah Anda yakin ingin menghapus artikel "${itemTitle}"?`,
    );
    if (!confirmed) {
      return;
    }

    setDeletingId(id);
    const res: DeleteBeritaResult = await onDeleteBerita(id);
    setDeletingId(null);

    if (res.success) {
      setAlertType('success');
      setAlertMessage(res.message);
      setTimeout(() => setAlertMessage(null), 3000);
    } else {
      setAlertType('error');
      setAlertMessage(res.message);
    }
  };

  const handleTogglePublish = async (item: BeritaItem): Promise<void> => {
    const newStatus: boolean = !item.isPublished;
    const res: UpdateBeritaResult = await onUpdateBerita(item.id, {
      isPublished: newStatus,
    });
    if (res.success) {
      setAlertType('success');
      setAlertMessage(
        newStatus ? 'Artikel berhasil dipublikasikan.' : 'Artikel diubah menjadi Draft.',
      );
      setTimeout(() => setAlertMessage(null), 2500);
    }
  };

  return (
    <div
      className="fixed inset-0 z-100 bg-glass-backdrop/80 backdrop-blur-2xl flex items-center justify-center p-4 sm:p-6 overflow-y-auto"
      onClick={onClose}
      role="dialog"
      aria-modal="true"
      id="cms-dashboard-modal"
    >
      <div
        className="w-full max-w-4xl bg-glass-surface/90 backdrop-blur-3xl border border-white/20 rounded-3xl p-6 sm:p-8 relative shadow-2xl shadow-black/80 my-auto flex flex-col max-h-[90vh]"
        onClick={(e) => e.stopPropagation()}
      >
        {/* Top Header */}
        <div className="flex flex-col sm:flex-row sm:items-center justify-between pb-5 border-b border-white/10 gap-4">
          <div className="flex items-center gap-3">
            <div className="w-12 h-12 rounded-2xl bg-linear-to-br from-violet-500 to-indigo-600 flex items-center justify-center text-white font-extrabold text-base border border-white/30 shadow-lg shadow-indigo-500/30">
              {user.name.slice(0, 2).toUpperCase()}
            </div>
            <div className="flex flex-col">
              <div className="flex items-center gap-2">
                <span className="text-lg font-extrabold text-white tracking-tight">
                  {user.name}
                </span>
                <span className="px-2 py-0.5 rounded-full text-[10px] font-bold tracking-wider uppercase bg-violet-500/20 text-violet-300 border border-violet-500/30">
                  {user.role}
                </span>
              </div>
              <span className="text-xs text-slate-400">{user.email}</span>
            </div>
          </div>

          <div className="flex items-center gap-3">
            <button
              type="button"
              className="py-1.5 px-3.5 rounded-xl text-xs font-semibold text-rose-300 bg-rose-500/10 border border-rose-500/20 hover:bg-rose-500/20 transition-all cursor-pointer"
              onClick={() => {
                onLogout();
                onClose();
              }}
            >
              Keluar Sesi
            </button>
            <button
              type="button"
              className="w-8 h-8 rounded-full bg-white/5 border border-white/10 text-slate-400 flex items-center justify-center hover:bg-rose-500/80 hover:text-white transition-all cursor-pointer"
              onClick={onClose}
              aria-label="Tutup modal"
            >
              ✕
            </button>
          </div>
        </div>

        {/* Tab Selector & Stats Summary */}
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 my-5">
          <div className="flex items-center gap-2 p-1 bg-white/5 rounded-xl border border-white/10">
            <button
              type="button"
              className={`py-2 px-4 rounded-lg text-xs font-semibold transition-all cursor-pointer ${
                activeTab === 'manage'
                  ? 'bg-linear-to-r from-violet-600 via-indigo-600 to-blue-600 text-white shadow-md'
                  : 'text-slate-400 hover:text-white'
              }`}
              onClick={() => {
                setActiveTab('manage');
                setAlertMessage(null);
              }}
            >
              📰 Kelola Artikel ({beritaList.length})
            </button>
            <button
              type="button"
              className={`py-2 px-4 rounded-lg text-xs font-semibold transition-all cursor-pointer ${
                activeTab === 'create'
                  ? 'bg-linear-to-r from-violet-600 via-indigo-600 to-blue-600 text-white shadow-md'
                  : 'text-slate-400 hover:text-white'
              }`}
              onClick={() => {
                setActiveTab('create');
                setAlertMessage(null);
              }}
            >
              ✍️ Tulis Warta Baru
            </button>
          </div>

          <div className="flex items-center gap-3 text-xs text-slate-400">
            <span>
              Total Terbit:{' '}
              <strong className="text-emerald-400">
                {beritaList.filter((b: BeritaItem) => b.isPublished).length}
              </strong>
            </span>
            <span className="w-px h-3 bg-white/15"></span>
            <span>
              Draft:{' '}
              <strong className="text-amber-400">
                {beritaList.filter((b: BeritaItem) => !b.isPublished).length}
              </strong>
            </span>
          </div>
        </div>

        {/* Feedback Alert */}
        {alertMessage && (
          <div
            className={`p-3.5 mb-4 rounded-xl text-xs font-semibold flex items-center gap-2.5 border ${
              alertType === 'success'
                ? 'bg-emerald-500/10 border-emerald-500/30 text-emerald-300'
                : 'bg-rose-500/10 border-rose-500/30 text-rose-300'
            }`}
          >
            <span>{alertType === 'success' ? '✅' : '⚠️'}</span>
            <span>{alertMessage}</span>
          </div>
        )}

        {/* Tab Content Container */}
        <div className="flex-1 overflow-y-auto pr-1">
          {activeTab === 'manage' && (
            <div className="flex flex-col gap-3">
              {beritaList.length === 0 ? (
                <div className="py-12 text-center text-slate-500 text-sm">
                  Belum ada artikel. Klik tab &quot;Tulis Warta Baru&quot; untuk mulai menerbitkan artikel pertama Anda.
                </div>
              ) : (
                beritaList.map((item: BeritaItem) => (
                  <div
                    key={item.id}
                    className="flex flex-col sm:flex-row sm:items-center justify-between p-4 rounded-2xl bg-white/5 border border-white/10 hover:border-white/20 transition-all gap-4"
                  >
                    <div className="flex items-center gap-4 min-w-0">
                      <img
                        src={item.imageUrl}
                        alt={item.title}
                        className="w-16 h-16 rounded-xl object-cover shrink-0"
                      />
                      <div className="flex flex-col min-w-0">
                        <div className="flex items-center gap-2 mb-1">
                          <span className="px-2 py-0.5 rounded-full text-[10px] font-bold uppercase bg-white/10 text-cyan-300">
                            {item.category}
                          </span>
                          <button
                            type="button"
                            className={`px-2 py-0.5 rounded-full text-[10px] font-bold uppercase cursor-pointer border transition-all ${
                              item.isPublished
                                ? 'bg-emerald-500/15 border-emerald-500/30 text-emerald-300 hover:bg-emerald-500/25'
                                : 'bg-amber-500/15 border-amber-500/30 text-amber-300 hover:bg-amber-500/25'
                            }`}
                            onClick={() => handleTogglePublish(item)}
                            title="Klik untuk mengubah status publikasi"
                          >
                            {item.isPublished ? '● Published' : '○ Draft'}
                          </button>
                        </div>
                        <h4 className="text-sm font-bold text-white truncate max-w-md">
                          {item.title}
                        </h4>
                        <span className="text-[11px] text-slate-500">
                          {formatIndonesianDate(item.createdAt)} • Penulis: {item.author.name}
                        </span>
                      </div>
                    </div>

                    <div className="flex items-center gap-2 shrink-0 self-end sm:self-center">
                      <button
                        type="button"
                        className="py-1.5 px-3 rounded-lg text-xs font-semibold text-slate-200 bg-white/10 hover:bg-white/20 transition-all cursor-pointer"
                        onClick={() => onOpenEditModal(item)}
                      >
                        ✏️ Edit
                      </button>
                      <button
                        type="button"
                        className="py-1.5 px-3 rounded-lg text-xs font-semibold text-rose-300 bg-rose-500/15 hover:bg-rose-500/25 border border-rose-500/20 transition-all cursor-pointer disabled:opacity-50"
                        onClick={() => handleDelete(item.id, item.title)}
                        disabled={deletingId === item.id}
                      >
                        {deletingId === item.id ? 'Menghapus...' : '🗑️ Hapus'}
                      </button>
                    </div>
                  </div>
                ))
              )}
            </div>
          )}

          {activeTab === 'create' && (
            <form onSubmit={handleCreateSubmit} className="flex flex-col gap-4">
              <div className="flex flex-col gap-1.5">
                <label
                  htmlFor="cms-title"
                  className="text-xs font-semibold text-slate-400 uppercase tracking-wider"
                >
                  Judul Warta
                </label>
                <input
                  id="cms-title"
                  type="text"
                  className="py-3 px-4 rounded-xl bg-white/5 border border-white/15 text-white placeholder:text-slate-500 outline-none focus:border-violet-500 focus:ring-2 focus:ring-violet-500/25 transition-all text-sm"
                  placeholder="Contoh: Terobosan Komputasi Kuantum Skalabilitas Tinggi..."
                  value={title}
                  onChange={(e) => setTitle(e.target.value)}
                  disabled={isSubmitting}
                  required
                />
              </div>

              <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <div className="flex flex-col gap-1.5">
                  <label
                    htmlFor="cms-category"
                    className="text-xs font-semibold text-slate-400 uppercase tracking-wider"
                  >
                    Kategori
                  </label>
                  <select
                    id="cms-category"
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
                    <span>Publikasikan ke Landing Page Langsung</span>
                  </label>
                </div>
              </div>

              <div className="flex flex-col gap-1.5">
                <label
                  htmlFor="cms-content"
                  className="text-xs font-semibold text-slate-400 uppercase tracking-wider"
                >
                  Konten / Naskah Warta
                </label>
                <textarea
                  id="cms-content"
                  rows={5}
                  className="py-3 px-4 rounded-xl bg-white/5 border border-white/15 text-white placeholder:text-slate-500 outline-none focus:border-violet-500 focus:ring-2 focus:ring-violet-500/25 transition-all text-sm leading-relaxed resize-y"
                  placeholder="Tuliskan analisis atau liputan berita Anda secara mendalam di sini..."
                  value={content}
                  onChange={(e) => setContent(e.target.value)}
                  disabled={isSubmitting}
                  required
                ></textarea>
              </div>

              {/* Cover Preview */}
              <div className="flex items-center gap-3 p-3 rounded-2xl bg-white/5 border border-white/10">
                <img
                  src={getCategoryImageUrl(category)}
                  alt={category}
                  className="w-14 h-14 rounded-xl object-cover"
                />
                <div className="flex flex-col">
                  <span className="text-xs font-bold text-white">
                    Cover Kurasi Unsplash ({category})
                  </span>
                  <span className="text-xs text-slate-400">
                    Otomatis dialokasikan foto resolusi tinggi berlisensi bebas.
                  </span>
                </div>
              </div>

              <button
                type="submit"
                className="w-full mt-2 py-3 px-6 rounded-xl font-bold text-sm text-white bg-linear-to-r from-violet-600 via-indigo-600 to-blue-600 hover:brightness-110 shadow-lg shadow-indigo-500/30 transition-all cursor-pointer disabled:opacity-50 flex items-center justify-center gap-2"
                disabled={isSubmitting}
              >
                {isSubmitting ? (
                  <span className="inline-block w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin"></span>
                ) : (
                  '🚀 Publikasikan Artikel Sekarang'
                )}
              </button>
            </form>
          )}
        </div>
      </div>
    </div>
  );
};
