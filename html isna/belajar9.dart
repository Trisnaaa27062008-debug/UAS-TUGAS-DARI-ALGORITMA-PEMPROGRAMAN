Future<String> ambilData() async {
  await Future.delayed(Duration(seconds: 2));

  return 'Data berhasil diambil';
}

Stream<int> hitungAngka() async* {
  for (int i = 1; i <= 5; i++) {
    await Future.delayed(Duration(seconds: 1));

    yield i;
  }
}

void main() async {
  print('Mulai program');

  String data = await ambilData();

  print(data);

  await for (int angka in hitungAngka()) {
    print('Angka: $angka');
  }

  print('Program selesai');
}