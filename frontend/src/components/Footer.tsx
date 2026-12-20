import type { FC } from 'react';

export const Footer: FC = () => {
  return (
    <footer
      className="border-t border-white/10 bg-glass-base/85 backdrop-blur-2xl py-14 mt-auto"
      id="main-footer"
    >

      <div className="container mx-auto px-6 flex flex-col gap-10">
        <div className="flex flex-col md:flex-row items-start justify-between gap-10">
          <div className="max-w-md flex flex-col gap-3">
            <div className="flex items-center gap-2.5 text-xl font-extrabold text-white">
              <span className="text-violet-400 text-2xl">◈</span>
              <span>WartaKaca</span>
            </div>
            {/* template-example:start */}
            <p className="text-sm text-slate-400 leading-relaxed">
              Portal berita berarsitektur enterprise dengan desain Glassmorphism,
              mengintegrasikan backend Go modular dengan React 19 SPA.
            </p>
            {/* template-example:end */}
          </div>

          <div className="flex flex-col gap-3">
            <span className="text-xs font-bold uppercase tracking-wider text-slate-500">
              Teknologi Inti
            </span>
            <div className="flex flex-wrap gap-2 max-w-sm">
              <span className="px-3 py-1 rounded-md text-xs font-semibold bg-white/5 border border-white/10 text-slate-300">
                Go 1.27
              </span>
              <span className="px-3 py-1 rounded-md text-xs font-semibold bg-white/5 border border-white/10 text-slate-300">
                PostgreSQL + pgx
              </span>
              <span className="px-3 py-1 rounded-md text-xs font-semibold bg-white/5 border border-white/10 text-slate-300">
                PostgreSQL
              </span>
              <span className="px-3 py-1 rounded-md text-xs font-semibold bg-white/5 border border-white/10 text-slate-300">
                React 19
              </span>
              <span className="px-3 py-1 rounded-md text-xs font-semibold bg-white/5 border border-white/10 text-slate-300">
                Tailwind CSS v4
              </span>
              <span className="px-3 py-1 rounded-md text-xs font-semibold bg-white/5 border border-white/10 text-slate-300">
                Strict TypeScript
              </span>
            </div>
          </div>
        </div>

        <div className="flex flex-col sm:flex-row items-center justify-between pt-6 border-t border-white/10 gap-4 text-xs text-slate-500">

          <p>
            © 2026 WartaKaca Platform. Dibangun dengan standar rekayasa perangkat lunak berkelas dunia.
          </p>
          <div className="flex items-center gap-4">
            <a
              href="#hero"
              className="text-xs font-semibold text-cyan-400 hover:text-white transition-colors duration-200 no-underline"
            >
              Kembali ke Atas ↑
            </a>
          </div>
        </div>
      </div>
    </footer>
  );
};
