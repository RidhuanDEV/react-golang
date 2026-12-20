import { useEffect, useState } from 'react';
import type { FC, FormEvent } from 'react';
import type { AccountResult } from '../services/account.js';
import type { AuthResult, LoginCredentials, RegisterCredentials } from '../types/auth.js';

type AuthMode = 'login' | 'register' | 'forgot';

interface AuthModalProps {
  isOpen: boolean;
  onClose: () => void;
  onLogin: (credentials: LoginCredentials) => Promise<AuthResult>;
  onRegister: (credentials: RegisterCredentials) => Promise<AuthResult>;
  onForgotPassword: (email: string) => Promise<AccountResult>;
  initialMode?: 'login' | 'register';
}

export const AuthModal: FC<AuthModalProps> = ({
  isOpen,
  onClose,
  onLogin,
  onRegister,
  onForgotPassword,
  initialMode = 'login',
}) => {
  const [mode, setMode] = useState<AuthMode>(initialMode);
  const [name, setName] = useState<string>('');
  const [email, setEmail] = useState<string>('');
  const [password, setPassword] = useState<string>('');
  const [isSubmitting, setIsSubmitting] = useState<boolean>(false);
  const [alertMessage, setAlertMessage] = useState<string | null>(null);
  const [alertType, setAlertType] = useState<'success' | 'error'>('success');

  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent): void => {
      if (e.key === 'Escape' && isOpen) {
        onClose();
      }
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [isOpen, onClose]);

  if (!isOpen) {
    return null;
  }

  const handleSubmit = async (e: FormEvent): Promise<void> => {
    e.preventDefault();
    setAlertMessage(null);

    if (mode === 'register' && name.trim().length === 0) {
      setAlertType('error');
      setAlertMessage('Nama lengkap wajib diisi.');
      return;
    }

    if (email.trim().length === 0 || !email.includes('@')) {
      setAlertType('error');
      setAlertMessage('Alamat email tidak valid.');
      return;
    }

    if (mode === 'forgot') {
      setIsSubmitting(true);
      const res: AccountResult = await onForgotPassword(email);
      setIsSubmitting(false);
      setAlertType(res.success ? 'success' : 'error');
      setAlertMessage(res.message);
      return;
    }

    // Same rule as the API (bcrypt uses at most 72 bytes).
    if (mode === 'register' && (password.length < 8 || password.length > 72)) {
      setAlertType('error');
      setAlertMessage('Kata sandi harus 8-72 karakter.');
      return;
    }

    if (password.length === 0) {
      setAlertType('error');
      setAlertMessage('Kata sandi wajib diisi.');
      return;
    }

    setIsSubmitting(true);

    if (mode === 'login') {
      const res: AuthResult = await onLogin({ email, password });
      if (res.success) {
        setAlertType('success');
        setAlertMessage(res.message || 'Berhasil masuk ke akun!');
        setTimeout(() => {
          setIsSubmitting(false);
          onClose();
        }, 600);
      } else {
        setAlertType('error');
        setAlertMessage(res.message || 'Gagal masuk. Periksa email dan password.');
        setIsSubmitting(false);
      }
    } else {
      const res: AuthResult = await onRegister({ name, email, password });
      if (res.success) {
        setAlertType('success');
        setAlertMessage(res.message || 'Pendaftaran berhasil!');
        setTimeout(() => {
          setIsSubmitting(false);
          onClose();
        }, 600);
      } else {
        setAlertType('error');
        setAlertMessage(res.message || 'Pendaftaran gagal.');
        setIsSubmitting(false);
      }
    }
  };

  const handleFillDemoAdmin = (): void => {
    setEmail('admin@wartakaca.id');
    setPassword('Password123!');
    setMode('login');
  };

  return (
    <div
      className="fixed inset-0 z-100 bg-glass-backdrop/80 backdrop-blur-2xl flex items-center justify-center p-4 sm:p-6 overflow-y-auto"
      onClick={onClose}
      role="dialog"
      aria-modal="true"
      id="auth-modal"
    >
      <div
        className="w-full max-w-md bg-glass-surface/90 backdrop-blur-3xl border border-white/20 rounded-3xl p-6 sm:p-8 relative shadow-2xl shadow-black/80 my-auto"
        onClick={(e) => e.stopPropagation()}
      >
        {/* Header */}
        <div className="flex items-start justify-between mb-6">
          <div className="flex flex-col gap-1">
            <h3 className="text-2xl font-extrabold text-white tracking-tight">
              {mode === 'login' ? 'Masuk ke WartaKaca' : mode === 'register' ? 'Buat Akun Penulis' : 'Lupa Kata Sandi'}
            </h3>
            <p className="text-xs text-slate-400">
              {mode === 'login'
                ? 'Akses CMS Dashboard untuk mengelola dan menerbitkan warta.'
                : mode === 'register'
                  ? 'Bergabunglah untuk mulai mempublikasikan warta berkualitas.'
                  : 'Masukkan email akun Anda, kami kirim link untuk membuat kata sandi baru.'}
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

        {/* Tab Selector */}
        <div className="flex items-center gap-1.5 p-1 bg-white/5 rounded-xl border border-white/10 mb-6">
          <button
            type="button"
            className={`flex-1 py-2 rounded-lg text-xs font-semibold transition-all cursor-pointer ${
              mode === 'login'
                ? 'bg-linear-to-r from-violet-600 via-indigo-600 to-blue-600 text-white shadow-md'
                : 'text-slate-400 hover:text-white'
            }`}
            onClick={() => {
              setMode('login');
              setAlertMessage(null);
            }}
          >
            Masuk
          </button>
          <button
            type="button"
            className={`flex-1 py-2 rounded-lg text-xs font-semibold transition-all cursor-pointer ${
              mode === 'register'
                ? 'bg-linear-to-r from-violet-600 via-indigo-600 to-blue-600 text-white shadow-md'
                : 'text-slate-400 hover:text-white'
            }`}
            onClick={() => {
              setMode('register');
              setAlertMessage(null);
            }}
          >
            Daftar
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

        {/* Auth Form */}
        <form onSubmit={handleSubmit} className="flex flex-col gap-4">
          {mode === 'register' && (
            <div className="flex flex-col gap-1.5">
              <label
                htmlFor="auth-name"
                className="text-xs font-semibold text-slate-400 uppercase tracking-wider"
              >
                Nama Lengkap
              </label>
              <input
                id="auth-name"
                type="text"
                className="py-3 px-4 rounded-xl bg-white/5 border border-white/15 text-white placeholder:text-slate-500 outline-none focus:border-violet-500 focus:ring-2 focus:ring-violet-500/25 transition-all text-sm"
                placeholder="cth: Ridhuan Arsitek"
                value={name}
                onChange={(e) => setName(e.target.value)}
                disabled={isSubmitting}
                required
              />
            </div>
          )}

          <div className="flex flex-col gap-1.5">
            <label
              htmlFor="auth-email"
              className="text-xs font-semibold text-slate-400 uppercase tracking-wider"
            >
              Alamat Email
            </label>
            <input
              id="auth-email"
              type="email"
              className="py-3 px-4 rounded-xl bg-white/5 border border-white/15 text-white placeholder:text-slate-500 outline-none focus:border-violet-500 focus:ring-2 focus:ring-violet-500/25 transition-all text-sm"
              placeholder="nama@domain.com"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              disabled={isSubmitting}
              required
            />
          </div>

          {mode !== 'forgot' && (
          <div className="flex flex-col gap-1.5">
            <label
              htmlFor="auth-password"
              className="text-xs font-semibold text-slate-400 uppercase tracking-wider"
            >
              Kata Sandi
            </label>
            <input
              id="auth-password"
              type="password"
              className="py-3 px-4 rounded-xl bg-white/5 border border-white/15 text-white placeholder:text-slate-500 outline-none focus:border-violet-500 focus:ring-2 focus:ring-violet-500/25 transition-all text-sm"
              placeholder={mode === 'register' ? 'Minimal 8 karakter' : 'Kata sandi Anda'}
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              autoComplete={mode === 'register' ? 'new-password' : 'current-password'}
              disabled={isSubmitting}
              required
            />
            {mode === 'login' && (
              <button
                type="button"
                className="self-end text-xs text-cyan-400 hover:underline cursor-pointer"
                onClick={() => {
                  setMode('forgot');
                  setAlertMessage(null);
                }}
              >
                Lupa kata sandi?
              </button>
            )}
          </div>
          )}

          <button
            type="submit"
            className="w-full mt-2 py-3 px-6 rounded-xl font-bold text-sm text-white bg-linear-to-r from-violet-600 via-indigo-600 to-blue-600 hover:brightness-110 shadow-lg shadow-indigo-500/30 transition-all cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed flex items-center justify-center gap-2"
            disabled={isSubmitting}
          >
            {isSubmitting ? (
              <span className="inline-block w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin"></span>
            ) : mode === 'login' ? (
              'Masuk ke Akun'
            ) : mode === 'register' ? (
              'Daftar Sekarang'
            ) : (
              'Kirim Link Reset'
            )}
          </button>
        </form>

        {/* Demo Credentials Quick Fill */}
        {mode === 'login' && (
          <div className="mt-5 pt-4 border-t border-white/10 flex items-center justify-between text-xs text-slate-400">
            <span>Akun Demo Admin:</span>
            <button
              type="button"
              className="text-cyan-400 hover:underline font-semibold cursor-pointer"
              onClick={handleFillDemoAdmin}
            >
              ⚡ Isi Otomatis
            </button>
          </div>
        )}
      </div>
    </div>
  );
};
