void main() {
  // List
  List<String> nama = ['Ani', 'Budi', 'Citra'];

  nama.add('Dina');

  print('Daftar nama: $nama');
  print(nama[0]);

  // Set
  Set<int> angka = {1, 2, 3, 3, 4};

  print('Set: $angka');

  // Map
  Map<String, dynamic> mahasiswa = {
    'nama': 'Trisna',
    'prodi': 'Sistem Informasi',
    'semester': 1,
    'aktif': true,
  };

  print(mahasiswa['nama']);
  print(mahasiswa['prodi']);
  print(mahasiswa['semester']);
}