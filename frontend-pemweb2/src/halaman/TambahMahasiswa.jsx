import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { simpanMahasiswa } from '../api/layananMahasiswa'
import { ekstrakGalatServer } from '../api/adapterBackend'

export default function TambahMahasiswa() {
  const [programStudiId, setProgramStudiId] = useState('1')
  const [nim, setNim] = useState('')
  const [nama, setNama] = useState('')
  const [email, setEmail] = useState('')
  const [angkatan, setAngkatan] = useState('2024')
  const [ipk, setIpk] = useState('3.50')
  const [aktif, setAktif] = useState(true)

  const [pesanGalat, setPesanGalat] = useState('')
  const [galatValidasi, setGalatValidasi] = useState({})
  const [sedangMemuat, setSedangMemuat] = useState(false)
  const navigasi = useNavigate()

  async function tanganiSimpan(peristiwa) {
    peristiwa.preventDefault()
    setPesanGalat('')
    setGalatValidasi({})
    setSedangMemuat(true)

    try {
      await simpanMahasiswa({
        program_studi_id: Number(programStudiId),
        nim: nim.trim(),
        nama: nama.trim(),
        email: email.trim(),
        angkatan: angkatan === '' ? 0 : Number(angkatan),
        ipk: ipk === '' ? 0 : parseFloat(ipk),
        aktif: aktif,
      })
      navigasi('/mahasiswa')
    } catch (galat) {
      const info = ekstrakGalatServer(galat)
      setPesanGalat(info.pesan)
      setGalatValidasi(info.validasi)
    } finally {
      setSedangMemuat(false)
    }
  }

  return (
    <div style={{ maxWidth: 460, margin: '40px auto' }}>
      <h1>Tambah Mahasiswa</h1>
      {pesanGalat && <p style={{ color: 'crimson' }}>{pesanGalat}</p>}

      <form onSubmit={tanganiSimpan}>
        <div style={{ marginBottom: 12 }}>
          <label htmlFor="program-studi">Program Studi</label>
          <select
            id="program-studi"
            value={programStudiId}
            onChange={(e) => setProgramStudiId(e.target.value)}
            style={{ display: 'block', width: '100%', padding: 6, marginTop: 4 }}
          >
            <option value="1">1 - Informatika</option>
            <option value="2">2 - Teknik Komputer</option>
            <option value="3">3 - Teknik Elektro</option>
          </select>
          {galatValidasi.program_studi_id && (
            <small style={{ color: 'crimson' }}>{galatValidasi.program_studi_id}</small>
          )}
        </div>

        <div style={{ marginBottom: 12 }}>
          <label htmlFor="nim">NIM</label>
          <input
            id="nim"
            type="text"
            placeholder="Contoh: H1H024061"
            value={nim}
            onChange={(e) => setNim(e.target.value)}
            style={{ display: 'block', width: '100%', padding: 6, marginTop: 4 }}
          />
          {galatValidasi.nim && (
            <small style={{ color: 'crimson' }}>{galatValidasi.nim}</small>
          )}
        </div>

        <div style={{ marginBottom: 12 }}>
          <label htmlFor="nama">Nama Lengkap</label>
          <input
            id="nama"
            type="text"
            value={nama}
            onChange={(e) => setNama(e.target.value)}
            style={{ display: 'block', width: '100%', padding: 6, marginTop: 4 }}
          />
          {galatValidasi.nama && (
            <small style={{ color: 'crimson' }}>{galatValidasi.nama}</small>
          )}
        </div>

        <div style={{ marginBottom: 12 }}>
          <label htmlFor="email">Email</label>
          <input
            id="email"
            type="text"
            placeholder="nama@mhs.unsoed.ac.id"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            style={{ display: 'block', width: '100%', padding: 6, marginTop: 4 }}
          />
          {galatValidasi.email && (
            <small style={{ color: 'crimson' }}>{galatValidasi.email}</small>
          )}
        </div>

        <div style={{ marginBottom: 12 }}>
          <label htmlFor="angkatan">Angkatan</label>
          <input
            id="angkatan"
            type="number"
            value={angkatan}
            onChange={(e) => setAngkatan(e.target.value)}
            style={{ display: 'block', width: '100%', padding: 6, marginTop: 4 }}
          />
          {galatValidasi.angkatan && (
            <small style={{ color: 'crimson' }}>{galatValidasi.angkatan}</small>
          )}
        </div>

        <div style={{ marginBottom: 12 }}>
          <label htmlFor="ipk">IPK</label>
          <input
            id="ipk"
            type="number"
            step="0.01"
            value={ipk}
            onChange={(e) => setIpk(e.target.value)}
            style={{ display: 'block', width: '100%', padding: 6, marginTop: 4 }}
          />
          {galatValidasi.ipk && (
            <small style={{ color: 'crimson' }}>{galatValidasi.ipk}</small>
          )}
        </div>

        <div style={{ marginBottom: 16 }}>
          <label>
            <input
              type="checkbox"
              checked={aktif}
              onChange={(e) => setAktif(e.target.checked)}
              style={{ marginRight: 6 }}
            />
            Status Mahasiswa Aktif
          </label>
        </div>

        <button type="submit" disabled={sedangMemuat}>
          {sedangMemuat ? 'Menyimpan...' : 'Simpan'}
        </button>
        <Link to="/mahasiswa" style={{ marginLeft: 12 }}>
          Batal
        </Link>
      </form>
    </div>
  )
}