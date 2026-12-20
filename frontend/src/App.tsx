import { useState } from 'react';
import type { FC } from 'react';
import { Navbar } from './components/Navbar.js';
import { AuthModal } from './components/AuthModal.js';
import { AdminModal } from './components/AdminModal.js';
import { AccountLinkModal } from './components/AccountLinkModal.js';
import { VerificationBanner } from './components/VerificationBanner.js';
import { Footer } from './components/Footer.js';
import { useAuth } from './hooks/useAuth.js';
import type { AccountLink } from './services/account.js';
import { forgotPasswordApi, takeAccountLinkFromUrl } from './services/account.js';
// template-example:start
import { Hero } from './components/Hero.js';
import { BeritaSection } from './components/BeritaSection.js';
import { BeritaModal } from './components/BeritaModal.js';
import { CmsDashboardModal } from './components/CmsDashboardModal.js';
import { EditBeritaModal } from './components/EditBeritaModal.js';
import type {
  BeritaFilterCategory,
  BeritaItem,
  CreateBeritaInput,
  CreateBeritaResult,
  DeleteBeritaResult,
  UpdateBeritaInput,
  UpdateBeritaResult,
} from './types/berita.js';
import { useBerita } from './hooks/useBerita.js';
import { createBeritaApi, deleteBeritaApi, updateBeritaApi } from './services/api.js';
// template-example:end

export const App: FC = () => {
  const auth = useAuth();
  const { user, isAdmin, login, register, logout } = auth;
  const [isAdminModalOpen, setIsAdminModalOpen] = useState<boolean>(false);
  // Read once on first render: links from account emails (reset / verify).
  const [accountLink, setAccountLink] = useState<AccountLink | null>(takeAccountLinkFromUrl);
  const [isAuthModalOpen, setIsAuthModalOpen] = useState<boolean>(false);

  // template-example:start
  const { isAuthenticated, sessionKey } = auth;
  const {
    beritaList,
    meta,
    selectedCategory,
    searchKeyword,
    isLoading,
    isLiveBackend,
    setCategory,
    setSearchKeyword,
    setPage,
    reload,
  } = useBerita({ sessionKey });

  // Modals state
  const [selectedBerita, setSelectedBerita] = useState<BeritaItem | null>(null);
  const [isCmsModalOpen, setIsCmsModalOpen] = useState<boolean>(false);
  const [editingBerita, setEditingBerita] = useState<BeritaItem | null>(null);
  const [isEditModalOpen, setIsEditModalOpen] = useState<boolean>(false);

  const handleCategoryChange = (category: BeritaFilterCategory): void => {
    setCategory(category);
    const element: HTMLElement | null = document.getElementById('berita-section');
    if (element) {
      element.scrollIntoView({ behavior: 'smooth' });
    }
  };

  const handlePageChange = (newPage: number): void => {
    setPage(newPage);
    const element: HTMLElement | null = document.getElementById('berita-section');
    if (element) {
      element.scrollIntoView({ behavior: 'smooth' });
    }
  };

  const handleExploreClick = (): void => {
    const element: HTMLElement | null = document.getElementById('berita-section');
    if (element) {
      element.scrollIntoView({ behavior: 'smooth' });
    }
  };

  const handleOpenCreateFlow = (): void => {
    if (!isAuthenticated) {
      setIsAuthModalOpen(true);
    } else {
      setIsCmsModalOpen(true);
    }
  };

  const handleCreateBerita = async (
    input: CreateBeritaInput,
  ): Promise<CreateBeritaResult> => {
    const res: CreateBeritaResult = await createBeritaApi(input);
    if (res.success) {
      reload();
    }
    return res;
  };

  const handleUpdateBerita = async (
    id: string,
    input: UpdateBeritaInput,
  ): Promise<UpdateBeritaResult> => {
    const res: UpdateBeritaResult = await updateBeritaApi(id, input);
    if (res.success) {
      reload();
      if (selectedBerita && selectedBerita.id === id && res.item) {
        setSelectedBerita(res.item);
      }
    }
    return res;
  };

  const handleDeleteBerita = async (id: string): Promise<DeleteBeritaResult> => {
    const res: DeleteBeritaResult = await deleteBeritaApi(id);
    if (res.success) {
      reload();
      if (selectedBerita && selectedBerita.id === id) {
        setSelectedBerita(null);
      }
    }
    return res;
  };

  const handleOpenEditModal = (berita: BeritaItem): void => {
    setEditingBerita(berita);
    setIsEditModalOpen(true);
  };

  const featuredItem: BeritaItem | null =
    beritaList.length > 0 ? beritaList[0] : null;
  // template-example:end

  return (
    <div className="app-container">
      {/* Animated Ambient Glowing Orbs Background */}
      <div className="ambient-background" aria-hidden="true">
        <div className="orb orb-1"></div>
        <div className="orb orb-2"></div>
        <div className="orb orb-3"></div>
      </div>

      {/* Grid Mesh Texture */}
      <div className="mesh-pattern" aria-hidden="true"></div>

      {/* Top Navbar */}
      <Navbar
        user={user}
        onOpenAuthModal={() => setIsAuthModalOpen(true)}
        onOpenAdminPanel={() => setIsAdminModalOpen(true)}
        onLogout={logout}
        // template-example:start
        isLiveBackend={isLiveBackend}
        onOpenCmsDashboard={() => setIsCmsModalOpen(true)}
        onOpenCreateModal={handleOpenCreateFlow}
        onSelectCategory={handleCategoryChange}
        // template-example:end
      />

      {user && !user.emailVerifiedAt && <VerificationBanner />}

      <main>
        {/* template-example:start */}
        <Hero
          featuredBerita={featuredItem}
          onSelectBerita={(item: BeritaItem) => setSelectedBerita(item)}
          onExploreClick={handleExploreClick}
        />

        <BeritaSection
          beritaList={beritaList}
          meta={meta}
          selectedCategory={selectedCategory}
          searchKeyword={searchKeyword}
          isLoading={isLoading}
          onSelectCategory={handleCategoryChange}
          onSearchChange={setSearchKeyword}
          onPageChange={handlePageChange}
          onSelectBerita={(item: BeritaItem) => setSelectedBerita(item)}
        />
        {/* template-example:end */}
      </main>

      {/* Footer */}
      <Footer />

      {/* template-example:start */}
      {/* Article Reader Modal */}
      <BeritaModal
        berita={selectedBerita}
        onClose={() => setSelectedBerita(null)}
      />
      {/* template-example:end */}

      {/* Auth Modal (Login / Register) */}
      <AuthModal
        isOpen={isAuthModalOpen}
        onClose={() => setIsAuthModalOpen(false)}
        onLogin={login}
        onRegister={register}
        onForgotPassword={forgotPasswordApi}
      />

      {/* Links from account emails: password reset & email verification */}
      <AccountLinkModal
        link={accountLink}
        onClose={() => setAccountLink(null)}
        onOpenLogin={() => {
          setAccountLink(null);
          setIsAuthModalOpen(true);
        }}
      />

      {/* template-example:start */}
      {/* CMS Management Dashboard Modal */}
      <CmsDashboardModal
        isOpen={isCmsModalOpen}
        onClose={() => setIsCmsModalOpen(false)}
        user={user}
        beritaList={beritaList}
        onCreateBerita={handleCreateBerita}
        onUpdateBerita={handleUpdateBerita}
        onDeleteBerita={handleDeleteBerita}
        onOpenEditModal={handleOpenEditModal}
        onLogout={logout}
      />
      {/* template-example:end */}

      {/* Admin Panel (ADMIN only; the API enforces it too) */}
      <AdminModal
        isOpen={isAdminModalOpen && isAdmin}
        onClose={() => setIsAdminModalOpen(false)}
        currentUser={user}
        // template-example:start
        onDataChanged={reload}
        // template-example:end
      />

      {/* template-example:start */}
      {/* Edit Article Modal */}
      <EditBeritaModal
        berita={editingBerita}
        isOpen={isEditModalOpen}
        onClose={() => {
          setIsEditModalOpen(false);
          setEditingBerita(null);
        }}
        onUpdate={handleUpdateBerita}
      />
      {/* template-example:end */}
    </div>
  );
};

export default App;
