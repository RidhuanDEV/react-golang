import { useState } from 'react';
import type { FC } from 'react';
import type { AccountResult } from '../services/account.js';
import { resendVerificationApi } from '../services/account.js';

/** Shown to signed-in users whose email is not verified yet. */
export const VerificationBanner: FC = () => {
  const [result, setResult] = useState<AccountResult | null>(null);
  const [isSending, setIsSending] = useState<boolean>(false);

  const handleResend = async (): Promise<void> => {
    setIsSending(true);
    setResult(await resendVerificationApi());
    setIsSending(false);
  };

  return (
    <div
      role="status"
      className="relative z-10 mx-auto max-w-7xl mt-24 -mb-16 px-4 sm:px-6"
      id="verification-banner"
    >
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2 rounded-xl border border-amber-500/30 bg-amber-500/10 px-4 py-3 text-xs text-amber-200">
        <span>{result ? result.message : '📧 Email Anda belum diverifikasi. Cek kotak masuk untuk link verifikasi.'}</span>
        {!result?.success && (
          <button
            type="button"
            className="self-start sm:self-auto font-semibold text-amber-300 hover:underline cursor-pointer disabled:opacity-50"
            onClick={() => void handleResend()}
            disabled={isSending}
          >
            {isSending ? 'Mengirim...' : 'Kirim ulang link'}
          </button>
        )}
      </div>
    </div>
  );
};
