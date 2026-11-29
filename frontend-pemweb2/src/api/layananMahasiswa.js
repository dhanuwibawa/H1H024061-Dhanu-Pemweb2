import klien from './klien'
import { bentukParameterDaftar, normalisasiResponsDaftar } from './adapterBackend'

export async function ambilDaftarMahasiswa(parameter) {
  const paramsTersesuaikan = bentukParameterDaftar(parameter)
  const respons = await klien.get('/mahasiswa', { params: paramsTersesuaikan })
  return normalisasiResponsDaftar(respons.data)
}

export async function ambilDetailMahasiswa(id) {
  const respons = await klien.get(`/mahasiswa/${id}`)
  return respons.data
}

export async function simpanMahasiswa(data) {
  const respons = await klien.post('/mahasiswa', data)
  return respons.data
}

export async function hapusMahasiswa(id) {
  const respons = await klien.delete(`/mahasiswa/${id}`)
  return respons.data
}