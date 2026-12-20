import type { BeritaItem } from '../types/berita.js';
import { getCategoryImageUrl } from '../utils/media.js';

export const INITIAL_MOCK_BERITA: BeritaItem[] = [
  {
    id: 'mock-1',
    title: 'Transformasi Arsitektur Backend Modern dengan Go dan Monolith Modular',
    slug: 'transformasi-arsitektur-backend-modern-go',
    content:
      'Dalam era rekayasa perangkat lunak berskala besar, pemilihan arsitektur backend memainkan peranan yang sangat fundamental. Go menghadirkan pendekatan sederhana dengan package yang jelas, interface kecil dan concurrency bawaan. Dikombinasikan dengan binary tunggal yang cepat dan hemat memori, para engineer dapat membangun sistem yang tangguh, mudah diuji (testable), serta siap menghadapi beban komputasi tinggi tanpa mengorbankan keterbacaan kode.',
    category: 'Teknologi',
    isPublished: true,
    createdAt: '2026-03-01T08:30:00.000Z',
    updatedAt: '2026-03-01T08:30:00.000Z',
    author: {
      id: 'auth-1',
      name: 'Ridhuan Dev',
    },
    imageUrl: getCategoryImageUrl('Teknologi'),
    readTimeMinutes: 4,
  },
  {
    id: 'mock-2',
    title: 'Strategi Akselerasi Startup Teknologi dalam Mengadopsi Glassmorphism UI',
    slug: 'strategi-akselerasi-startup-glassmorphism-ui',
    content:
      'Desain antarmuka pengguna tidak lagi hanya sekadar fungsionalitas murni, melainkan jembatan emosional antara produk dan pengguna. Konsep Glassmorphism menghadirkan kedalaman visual (*visual depth*), hierarki berlapis, dan keanggunan futuristik yang meningkatkan konversi pengguna hingga 35%. Artikel ini mengulas implementasi CSS backdrop-filter dan gradasi border bercahaya yang presisi.',
    category: 'Desain',
    isPublished: true,
    createdAt: '2026-02-28T14:15:00.000Z',
    updatedAt: '2026-02-28T14:15:00.000Z',
    author: {
      id: 'auth-2',
      name: 'Sarah Wijaya',
    },
    imageUrl: getCategoryImageUrl('Desain'),
    readTimeMinutes: 3,
  },
  {
    id: 'mock-3',
    title: 'Eksplorasi Quantum Computing: Babak Baru Perlindungan Kriptografi Data',
    slug: 'eksplorasi-quantum-computing-kriptografi-data',
    content:
      'Perkembangan komputasi kuantum bergerak jauh lebih cepat dari proyeksi dekade sebelumnya. Para peneliti di seluruh dunia mulai merumuskan algoritma kriptografi pasca-kuantum (*Post-Quantum Cryptography*) untuk mengamankan data perbankan dan infrastruktur kritis dari potensi serangan dekripsi masif di masa depan.',
    category: 'Sains',
    isPublished: true,
    createdAt: '2026-02-27T10:00:00.000Z',
    updatedAt: '2026-02-27T10:00:00.000Z',
    author: {
      id: 'auth-3',
      name: 'Dr. Hendra Gunawan',
    },
    imageUrl: getCategoryImageUrl('Sains'),
    readTimeMinutes: 5,
  },
  {
    id: 'mock-4',
    title: 'Tren Ekonomi Digital 2026: Mengapa Desentralisasi Keuangan Semakin Relevan',
    slug: 'tren-ekonomi-digital-2026-desentralisasi-keuangan',
    content:
      'Integrasi kecerdasan buatan dalam pemrosesan transaksi mikro dan smart contracts membuka efisiensi rantai pasok global yang belum pernah terjadi sebelumnya. Bank sentral dan institusi finansial global kini berlomba mengadopsi standar interoperabilitas terbuka guna menekan biaya perantara.',
    category: 'Bisnis',
    isPublished: true,
    createdAt: '2026-02-26T16:45:00.000Z',
    updatedAt: '2026-02-26T16:45:00.000Z',
    author: {
      id: 'auth-4',
      name: 'Anita Chandra',
    },
    imageUrl: getCategoryImageUrl('Bisnis'),
    readTimeMinutes: 4,
  },
  {
    id: 'mock-5',
    title: 'Mindful Productivity: Menjaga Keseimbangan Mental di Era Notifikasi Tanpa Henti',
    slug: 'mindful-productivity-menjaga-keseimbangan-mental',
    content:
      'Tekanan untuk selalu terkoneksi 24/7 menciptakan kejenuhan digital (*digital fatigue*). Menerapkan batasan fokus yang ketat, sesi kerja terisolasi (*deep work*), dan detoks gawai berkala terbukti memulihkan daya kreativitas insinyur dan kreator konten hingga dua kali lipat.',
    category: 'Gaya Hidup',
    isPublished: true,
    createdAt: '2026-02-25T09:20:00.000Z',
    updatedAt: '2026-02-25T09:20:00.000Z',
    author: {
      id: 'auth-5',
      name: 'Dimas Pratama',
    },
    imageUrl: getCategoryImageUrl('Gaya Hidup'),
    readTimeMinutes: 3,
  },
  {
    id: 'mock-6',
    title: 'Revolusi Bioinformatika dalam Pemetaan Genom Cepat Berbiaya Rendah',
    slug: 'revolusi-bioinformatika-pemetaan-genom-cepat',
    content:
      'Pemanfaatan model pembelajaran mesin terkini mempercepat analisis sekuens genom dari hitungan pekan menjadi beberapa jam saja. Terobosan ini membuka jalan pengobatan presisi (*precision medicine*) yang disesuaikan secara khusus dengan profil genetik individu pasien.',
    category: 'Sains',
    isPublished: true,
    createdAt: '2026-02-24T11:10:00.000Z',
    updatedAt: '2026-02-24T11:10:00.000Z',
    author: {
      id: 'auth-3',
      name: 'Dr. Hendra Gunawan',
    },
    imageUrl: getCategoryImageUrl('Sains'),
    readTimeMinutes: 4,
  },
];
