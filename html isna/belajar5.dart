void main() {
  int nilai = 85;

  if (nilai >= 90) {
    print('Nilai A');
  } else if (nilai >= 80) {
    print('Nilai B');
  } else if (nilai >= 70) {
    print('Nilai C');
  } else {
    print('Nilai D');
  }

  for (int i = 1; i <= 5; i++) {
    print('Perulangan ke-$i');
  }

  int angka = 1;

  while (angka <= 3) {
    print(angka);
    angka++;
  }
}