class Mahasiswa {
  String nama;
  String prodi;
  int semester;

  Mahasiswa(this.nama, this.prodi, this.semester);

  void tampilkanData() {
    print('Nama: $nama');
    print('Prodi: $prodi');
    print('Semester: $semester');
  }
}

void main() {
  Mahasiswa mhs1 = Mahasiswa(
    'Trisna',
    'Sistem Informasi',
    1,
  );

  mhs1.tampilkanData();
}