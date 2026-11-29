import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { ambilDaftarMahasiswa, hapusMahasiswa } from '../api/layananMahasiswa'
import { logout } from '../api/layananAuth'
import { ambilNamaBackend, ekstrakGalatServer } from '../api/adapterBackend'

export default function DaftarMahasiswa() {
  const [daftar, setDaftar] = useState([])
  const [meta, setMeta] = useState(null)
  const [halaman, setHalaman] = useState(1)
  const [cari, setCari] = useState('')
  const [sedangMemuat, setSedangMemuat] = useState(false)
  const [pesanGalat, setPesanGalat] = useState('')
  const [pesanSukses, setPesanSukses] = useState('')
  const [idDihapus, setIdDihapus] = useState(null)
  const [pemicuMuatUlang, setPemicuMuatUlang] = useState(0)
  const navigasi = useNavigate()

  useEffect(() => {
    let dibatalkan = false

    async function muatData() {
      setSedangMemuat(true)
      setPesanGalat('')
      try {
        const hasil = await ambilDaftarMahasiswa({
          page: halaman,
          cari: cari,
          per_halaman: 10,
        })
        if (dibatalkan === false) {
          setDaftar(hasil.data)
          setMeta(hasil.meta)
        }
      } catch (galat) {
        if (dibatalkan === false) {
          const info = ekstrakGalatServer(galat)
          setPesanGalat(info.pesan || 'Gagal memuat data mahasiswa')
        }
      } finally {
        if (dibatalkan === false) {
          setSedangMemuat(false)
        }
      }
    }

    const penunda = setTimeout(muatData, 400)
    return () => {
      dibatalkan = true
      clearTimeout(penunda)
    }
  }, [halaman, cari, pemicuMuatUlang])

  async function tanganiHapus(mahasiswa) {
    const setuju = window.confirm(
      `Yakin ingin menghapus data ${mahasiswa.nama} (${mahasiswa.nim})?`
    )
    if (!setuju) return

    setPesanGalat('')
    setPesanSukses('')
    setIdDihapus(mahasiswa.id)

    try {
      await hapusMahasiswa(mahasiswa.id)
      setPesanSukses(`Data ${mahasiswa.nama} berhasil dihapus.`)

      if (daftar.length === 1 && halaman > 1) {
        setHalaman(halaman - 1)
      } else {
        setPemicuMuatUlang((nilai) => nilai + 1)
      }
    } catch (galat) {
      const info = ekstrakGalatServer(galat)
      setPesanGalat(info.pesan)
    } finally {
      setIdDihapus(null)
    }
  }

  async function tanganiLogout() {
    try {
      await logout()
    } catch {
      // Abaikan jika token sudah tidak aktif
    } finally {
      sessionStorage.removeItem('token')
      navigasi('/login')
    }
  }

  return (
    <div style={{ maxWidth: 900, margin: '40px auto' }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <div>
          <h1 style={{ marginBottom: 4 }}>Daftar Mahasiswa</h1>
          <small>
            Sumber Data: <strong>{ambilNamaBackend()}</strong>
          </small>
        </div>
        <button type="button" onClick={tanganiLogout}>
          Keluar
        </button>
      </div>

      <div
        style={{
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
          marginTop: 16,
        }}
      >
        <input
          type="search"
          placeholder="Cari nama atau NIM"
          value={cari}
          onChange={(peristiwa) => {
            setHalaman(1)
            setCari(peristiwa.target.value)
          }}
        />
        <Link to="/mahasiswa/tambah">
          <button type="button">+ Tambah Mahasiswa</button>
        </Link>
      </div>

      {sedangMemuat && <p>Memuat data...</p>}
      {pesanSukses && <p style={{ color: 'green' }}>{pesanSukses}</p>}
      {pesanGalat && <p style={{ color: 'crimson' }}>{pesanGalat}</p>}
      {sedangMemuat === false && daftar.length === 0 && <p>Data tidak ditemukan</p>}

      <table border="1" cellPadding="8" style={{ width: '100%', marginTop: 16 }}>
        <thead>
          <tr>
            <th>NIM</th>
            <th>Nama</th>
            <th>Angkatan</th>
            <th>IPK</th>
            <th>Aksi</th>
          </tr>
        </thead>
        <tbody>
          {daftar.map((mahasiswa) => (
            <tr key={mahasiswa.id}>
              <td>{mahasiswa.nim}</td>
              <td>{mahasiswa.nama}</td>
              <td>{mahasiswa.angkatan}</td>
              <td>{mahasiswa.ipk}</td>
              <td>
                <button
                  type="button"
                  onClick={() => tanganiHapus(mahasiswa)}
                  disabled={idDihapus === mahasiswa.id}
                  style={{ color: 'crimson' }}
                >
                  {idDihapus === mahasiswa.id ? 'Menghapus...' : 'Hapus'}
                </button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>

      {meta && (
        <div style={{ marginTop: 16 }}>
          <button onClick={() => setHalaman(halaman - 1)} disabled={halaman <= 1}>
            Sebelumnya
          </button>
          <span style={{ margin: '0 12px' }}>
            Halaman {meta.current_page} dari {meta.last_page}
          </span>
          <button
            onClick={() => setHalaman(halaman + 1)}
            disabled={meta.current_page >= meta.last_page}
          >
            Berikutnya
          </button>
        </div>
      )}
    </div>
  )
}