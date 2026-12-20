import { useEffect, useState } from 'react';
import type { FC, FormEvent } from 'react';
import type { AccountLink, AccountResult } from '../services/account.js';
import { resetPasswordApi, verifyEmailApi } from '../services/account.js';
import { logoutApi, refreshSession } from '../services/auth.js';

interface AccountLinkModalProps {
  link: AccountLink | null;
  onClose: () => void;
  onOpenLogin: () => void;
}

const MIN_PASSWORD_LENGTH: number = 8;
const MAX_PASSWORD_LENGTH: number = 72;

const inputClass: string =
  'py-3 px-4 rounded-xl bg-white/5 border border-white/15 text-white placeholder:text-slate-500 outline-none focus:border-violet-500 focus:ring-2 focus:ring-violet-500/25 transition-all text-sm';

/** Handles the links from account emails: password reset and email verification. */
export const AccountLinkModal: FC<AccountLinkModalProps> = ({ link, onClose, onOpenLogin }) => {
  const [password, setPassword] = useState<string>('');
  const [confirmPassword, setConfirmPassword] = useState<string>('');
  const [isSubmitting, setIsSubmitting] = useState<boolean>(false);
  const [result, setResult] = useState<AccountResult | null>(null);

  // Verification needs no input: redeem the token as soon as the link opens.
  useEffect(() => {
    if (link?.kind !== 'verify-email') {
      return;
    }
    let isCancelled: boolean = false;
    void verifyEmailApi(link.token).then(async (res: AccountResult) => {
      if (isCancelled) return;
      setResult(res);
      if (res.success) {
        // Picks up emailVerifiedAt for a signed-in user; no-op otherwise.
        await refreshSession();
      }
    });
    return () => {
      isCancelled = true;
    };
  }, [link]);

  if (!link) {
    return null;
  }

  const handleReset = async (e: FormEvent): Promise<void> => {
    e.preventDefault();
    if (password.length < MIN_PASSWORD_LENGTH || password.length > MAX_PASSWORD_LENGTH) {
      setResult({ success: false, message: `Password harus ${MIN_PASSWORD_LENGTH}-${MAX_PASSWORD_LENGTH} karakter.` });
      return;
    }
    if (password !== confirmPassword) {
      setResult({ success: false, message: 'Konfirmasi password tidak sama.' });
      return;
    }
    setIsSubmitting(true);
    const res: AccountResult = await resetPasswordApi(link.token, password);
    setIsSubmitting(false);
    setResult(res);
    if (res.success) {
      // The API signed out every session; drop the local one too.
      await logoutApi();
    }
  };

  const isReset: boolean = link.kind === 'reset-password';
  const isDone: boolean = result?.success === true;

  return (
    <div
      className="fixed inset-0 z-100 bg-glass-backdrop/80 backdrop-blur-2xl flex items-center justify-center p-4 sm:p-6"
      role="dialog"
      aria-modal="true"
      aria-labelledby="account-link-title"
      id="account-link-modal"
    >
      <div className="w-full max-w-md bg-glass-surface/90 backdrop-blur-3xl border border-white/20 rounded-3xl p-6 sm:p-8 shadow-2xl shadow-black/80">
        <h3 id="account-link-title" className="text-2xl font-extrabold text-white tracking-tight mb-2">
          {isReset ? 'Buat Password Baru' : 'Verifikasi Email'}
        </h3>

        {result && (
          <div
            role="status"
            className={`p-3.5 my-4 rounded-xl text-xs font-semibold border ${
              result.success
                ? 'bg-emerald-500/10 border-emerald-500/30 text-emerald-300'
                : 'bg-rose-500/10 border-rose-500/30 text-rose-300'
            }`}
          >
            {result.message}
          </div>
        )}

        {!isReset && !result && <p className="text-sm text-slate-400 my-4">Memverifikasi email Anda...</p>}

        {isReset && !isDone && (
          <form onSubmit={handleReset} className="flex flex-col gap-4 mt-4">
            <label className="flex flex-col gap-1.5 text-xs font-semibold text-slate-400 uppercase tracking-wider">
              Password baru
              <input
                type="password"
                className={inputClass}
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                autoComplete="new-password"
                disabled={isSubmitting}
                required
              />
            </label>
            <label className="flex flex-col gap-1.5 text-xs font-semibold text-slate-400 uppercase tracking-wider">
              Ulangi password baru
              <input
                type="password"
                className={inputClass}
                value={confirmPassword}
                onChange={(e) => setConfirmPassword(e.target.value)}
                autoComplete="new-password"
                disabled={isSubmitting}
                required
              />
            </label>
            <button
              type="submit"
              className="w-full py-3 px-6 rounded-xl font-bold text-sm text-white bg-linear-to-r from-violet-600 via-indigo-600 to-blue-600 hover:brightness-110 transition-all cursor-pointer disabled:opacity-50"
              disabled={isSubmitting}
            >
              {isSubmitting ? 'Menyimpan...' : 'Simpan Password'}
            </button>
          </form>
        )}

        <div className="flex justify-end gap-2 mt-5">
          {isReset && isDone && (
            <button
              type="button"
              className="py-2 px-4 rounded-lg text-xs font-semibold text-white bg-violet-600 hover:bg-violet-500 cursor-pointer"
              onClick={onOpenLogin}
            >
              Masuk sekarang
            </button>
          )}
          <button
            type="button"
            className="py-2 px-4 rounded-lg text-xs font-semibold text-slate-300 bg-white/5 border border-white/10 hover:bg-white/10 cursor-pointer"
            onClick={onClose}
          >
            Tutup
          </button>
        </div>
      </div>
    </div>
  );
};
