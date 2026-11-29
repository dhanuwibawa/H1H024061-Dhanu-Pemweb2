const MODE_BACKEND = (import.meta.env.VITE_BACKEND_AKTIF || 'laravel').toLowerCase()

export const adalahFiber = MODE_BACKEND === 'fiber'

export function ambilNamaBackend() {
  return adalahFiber ? 'Fiber v3 (Go - Port 3000)' : 'Laravel 13 (PHP - Port 8000)'
}

export function ambilBaseUrlAktif() {
  return adalahFiber
    ? import.meta.env.VITE_API_FIBER
    : import.meta.env.VITE_API_LARAVEL
}

export function bentukPayloadLogin(email, kataSandi) {
  if (adalahFiber) {
    return { email, kata_sandi: kataSandi }
  }
  return { email, password: kataSandi }
}

export function bentukParameterDaftar({ page = 1, cari = '', per_halaman = 10 }) {
  if (adalahFiber) {
    return {
      halaman: page,
      per_halaman,
      cari,
    }
  }
  return {
    page,
    per_halaman,
    cari,
  }
}

export function normalisasiResponsDaftar(responsData) {
  const daftarMentah = Array.isArray(responsData.data) ? responsData.data : []

  const data = daftarMentah.map((item) => ({
    id: item.id ?? item.ID,
    nim: item.nim ?? item.Nim ?? '',
    nama: item.nama ?? item.Nama ?? '',
    angkatan: item.angkatan ?? item.Angkatan ?? '',
    ipk: item.ipk ?? item.Ipk ?? 0,
  }))

  const infoHalaman = adalahFiber
    ? responsData.pagination || {}
    : responsData.meta || {}

  const meta = adalahFiber
    ? {
        current_page: infoHalaman.halaman ?? 1,
        last_page: Math.max(infoHalaman.total_halaman ?? 1, 1),
        total: infoHalaman.total_data ?? data.length,
      }
    : {
        current_page: infoHalaman.current_page ?? 1,
        last_page: Math.max(infoHalaman.last_page ?? 1, 1),
        total: infoHalaman.total ?? data.length,
      }

  return { data, meta }
}

export function ekstrakGalatServer(galat) {
  if (!galat.response) {
    return {
      pesan: 'Tidak dapat menghubungi server',
      validasi: {},
    }
  }

  const tubuh = galat.response.data || {}
  const pesan = tubuh.pesan || tubuh.message || 'Terjadi kesalahan pada server'
  const validasiMentah = tubuh.errors || tubuh.galat || {}

  const validasi = {}
  for (const [kunciAsli, nilai] of Object.entries(validasiMentah)) {
    let kunci = kunciAsli.toLowerCase()
    if (kunci === 'programstudiid') kunci = 'program_studi_id'
    validasi[kunci] = Array.isArray(nilai) ? nilai[0] : nilai
  }

  return { pesan, validasi }
}