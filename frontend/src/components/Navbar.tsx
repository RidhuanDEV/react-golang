import type { FC } from 'react';
import type { AuthUser } from '../types/auth.js';
// template-example:start
import type { BeritaCategory } from '../types/berita.js';
// template-example:end

interface NavbarProps {
  user: AuthUser | null;
  onOpenAuthModal: () => void;
  /** Rendered only for ADMIN users. */
  onOpenAdminPanel: () => void;
  onLogout: () => void;
  // template-example:start
  isLiveBackend: boolean;
  onOpenCmsDashboard: () => void;
  onOpenCreateModal: () => void;
  onSelectCategory: (category: BeritaCategory) => void;
  // template-example:end
}

export const Navbar: FC<NavbarProps> = ({
  user,
  onOpenAuthModal,
  onOpenAdminPanel,
  onLogout,
  // template-example:start
  isLiveBackend,
  onOpenCmsDashboard,
  onOpenCreateModal,
  onSelectCategory,
  // template-example:end
}) => {
  return (
    <header
      className="sticky top-0 z-50 bg-glass-base/80 backdrop-blur-2xl border-b border-white/10 transition-all duration-300"
      id="main-header"
    >
      <div className="container mx-auto px-6 h-19 flex items-center justify-between gap-5">
        {/* Brand Logo */}
        <a
          href="#hero"
          className="flex items-center gap-3 no-underline group"
          id="brand-logo-link"
        >
          <div className="w-10 h-10 rounded-xl bg-linear-to-br from-violet-500 via-indigo-500 to-blue-500 flex items-center justify-center text-white shadow-lg shadow-violet-500/30 group-hover:rotate-6 group-hover:scale-105 transition-all duration-300">
            <svg
              width="20"
              height="20"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="2.2"
              strokeLinecap="round"
              strokeLinejoin="round"
            >
              <polygon points="12 2 2 7 12 12 22 7 12 2"></polygon>
              <polyline points="2 17 12 22 22 17"></polyline>
              <polyline points="2 12 12 17 22 12"></polyline>
            </svg>
          </div>
          <div className="flex flex-col">
            <span className="text-xl font-extrabold tracking-tight bg-linear-to-b from-white to-slate-300 bg-clip-text text-transparent">
              WartaKaca
            </span>
            <span className="text-xs font-semibold text-cyan-400 tracking-wider uppercase">
              Go + React
            </span>
          </div>
        </a>

        {/* template-example:start */}
        {/* Navigation Links */}
        <nav
          className="hidden md:flex items-center gap-1.5 bg-white/5 border border-white/10 py-1.5 px-3 rounded-full backdrop-blur-md"
          id="primary-nav"
        >
          <a
            href="#berita-section"
            className="text-xs font-medium text-slate-300 hover:text-white hover:bg-white/10 px-3.5 py-1.5 rounded-full transition-all duration-200 no-underline"
          >
            Berita Terkini
          </a>
          <button
            type="button"
            className="text-xs font-medium text-slate-300 hover:text-white hover:bg-white/10 px-3.5 py-1.5 rounded-full transition-all duration-200 cursor-pointer bg-transparent border-0"
            onClick={() => onSelectCategory('Teknologi')}
          >
            Teknologi
          </button>
          <button
            type="button"
            className="text-xs font-medium text-slate-300 hover:text-white hover:bg-white/10 px-3.5 py-1.5 rounded-full transition-all duration-200 cursor-pointer bg-transparent border-0"
            onClick={() => onSelectCategory('Bisnis')}
          >
            Bisnis
          </button>
          <button
            type="button"
            className="text-xs font-medium text-slate-300 hover:text-white hover:bg-white/10 px-3.5 py-1.5 rounded-full transition-all duration-200 cursor-pointer bg-transparent border-0"
            onClick={() => onSelectCategory('Sains')}
          >
            Sains
          </button>
        </nav>
        {/* template-example:end */}

        {/* Actions & Status */}
        <div className="flex items-center gap-3">
          {/* template-example:start */}
          {/* Live Status Badge */}
          <div
            className={`hidden sm:inline-flex items-center gap-2 py-1.5 px-3 rounded-full text-xs font-semibold backdrop-blur-md border ${
              isLiveBackend
                ? 'bg-emerald-500/10 border-emerald-500/30 text-emerald-400'
                : 'bg-amber-500/10 border-amber-500/30 text-amber-400'
            }`}
            title={
              isLiveBackend
                ? 'Terhubung langsung ke Go REST API'
                : 'Backend offline, memuat data mock secara otomatis'
            }
            id="api-status-badge"
          >
            <span
              className={`w-2 h-2 rounded-full ${
                isLiveBackend
                  ? 'bg-emerald-400 shadow-glow-emerald animate-pulse'
                  : 'bg-amber-400 shadow-glow-amber'
              }`}
            ></span>
            <span>{isLiveBackend ? 'API Live' : 'Demo'}</span>
          </div>
          {/* template-example:end */}

          {user ? (
            /* Logged in state */
            <div className="flex items-center gap-2">
              {/* template-example:start */}
              <button
                type="button"
                className="inline-flex items-center gap-2 py-1.5 px-3.5 rounded-xl text-xs font-bold text-white bg-linear-to-r from-violet-600 via-indigo-600 to-blue-600 border border-white/20 shadow-md hover:brightness-110 transition-all cursor-pointer"
                onClick={onOpenCmsDashboard}
                id="btn-cms-dashboard"
              >
                <span>⚡ CMS Admin</span>
              </button>
              {/* template-example:end */}

              {user.role === 'ADMIN' && (
                <button
                  type="button"
                  className="inline-flex items-center gap-2 py-1.5 px-3.5 rounded-xl text-xs font-bold text-amber-200 bg-amber-500/15 border border-amber-500/30 hover:bg-amber-500/25 transition-all cursor-pointer"
                  onClick={onOpenAdminPanel}
                  id="btn-admin-panel"
                >
                  <span>🛡️ Admin</span>
                </button>
              )}

              <div
                className="flex items-center gap-2 p-1 pl-2 pr-1 rounded-xl bg-white/5 border border-white/10"
                title={`Login sebagai: ${user.name} (${user.email})`}
              >
                <span className="text-xs font-semibold text-slate-300 max-w-28 truncate hidden lg:inline">
                  {user.name}
                </span>
                <div className="w-7 h-7 rounded-lg bg-violet-600 flex items-center justify-center text-white text-xs font-bold">
                  {user.name.slice(0, 1).toUpperCase()}
                </div>
                <button
                  type="button"
                  className="w-7 h-7 rounded-lg text-slate-400 hover:text-rose-400 hover:bg-rose-500/10 flex items-center justify-center text-xs transition-all cursor-pointer"
                  onClick={onLogout}
                  title="Keluar Sesi"
                >
                  🚪
                </button>
              </div>
            </div>
          ) : (
            /* Guest / Not logged in state */
            <div className="flex items-center gap-2">
              <button
                type="button"
                className="py-1.5 px-3 rounded-xl text-xs font-semibold text-slate-300 hover:text-white hover:bg-white/10 border border-white/10 transition-all cursor-pointer"
                onClick={onOpenAuthModal}
                id="btn-login-trigger"
              >
                Masuk
              </button>
              {/* template-example:start */}
              <button
                type="button"
                className="inline-flex items-center justify-center gap-1.5 px-3.5 py-1.5 text-xs font-semibold text-white bg-linear-to-r from-violet-600 via-indigo-600 to-blue-600 border border-white/20 rounded-xl shadow-lg shadow-indigo-500/30 hover:shadow-violet-500/50 hover:brightness-110 transition-all duration-200 cursor-pointer"
                onClick={onOpenCreateModal}
                id="btn-tulis-berita"
              >
                <span>✍️ Tulis Warta</span>
              </button>
              {/* template-example:end */}
            </div>
          )}
        </div>
      </div>
    </header>
  );
};
