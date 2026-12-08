import 'package:flutter/material.dart';

void main() {
  runApp(const MyApp());
}

class MyApp extends StatelessWidget {
  const MyApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      debugShowCheckedModeBanner: false,
      title: 'Kalkulator',
      theme: ThemeData(
        colorSchemeSeed: Colors.blue,
        useMaterial3: true,
      ),
      home: const CalculatorPage(),
    );
  }
}

class CalculatorPage extends StatefulWidget {
  const CalculatorPage({super.key});

  @override
  State<CalculatorPage> createState() =>
      _CalculatorPageState();
}

class _CalculatorPageState extends State<CalculatorPage> {
  final TextEditingController angka1 =
      TextEditingController();

  final TextEditingController angka2 =
      TextEditingController();

  String operasi = '+';
  String hasil = '0';

  void hitung() {
    double? a = double.tryParse(angka1.text);
    double? b = double.tryParse(angka2.text);

    if (a == null || b == null) {
      setState(() {
        hasil = 'Masukkan angka yang benar!';
      });
      return;
    }

    double total = 0;

    switch (operasi) {
      case '+':
        total = a + b;
        break;

      case '-':
        total = a - b;
        break;

      case '×':
        total = a * b;
        break;

      case '÷':
        if (b == 0) {
          setState(() {
            hasil = 'Tidak bisa dibagi nol!';
          });
          return;
        }
        total = a / b;
        break;
    }

    setState(() {
      hasil = total.toString();
    });
  }

  void reset() {
    angka1.clear();
    angka2.clear();

    setState(() {
      hasil = '0';
      operasi = '+';
    });
  }

  @override
  void dispose() {
    angka1.dispose();
    angka2.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('KALKULATOR'),
        centerTitle: true,
        backgroundColor: Colors.blue,
        foregroundColor: Colors.white,
      ),

      body: SingleChildScrollView(
        padding: const EdgeInsets.all(20),

        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [

            // IDENTITAS MAHASISWA
            Card(
              color: Colors.blue.shade50,
              child: const Padding(
                padding: EdgeInsets.all(18),

                child: Column(
                  children: [
                    Icon(
                      Icons.person,
                      size: 50,
                      color: Colors.blue,
                    ),

                    SizedBox(height: 10),

                    Text(
                      'IDENTITAS MAHASISWA',
                      style: TextStyle(
                        fontSize: 18,
                        fontWeight: FontWeight.bold,
                      ),
                    ),

                    SizedBox(height: 12),

                    Text('Nama: ARDI MUHAMMAD'),

                    SizedBox(height: 5),

                    Text('NIM: D0426301'),

                    SizedBox(height: 5),

                    Text('Program: Pemrograman Dasar'),
                  ],
                ),
              ),
            ),

            const SizedBox(height: 25),

            const Text(
              'Kalkulator Sederhana',
              textAlign: TextAlign.center,
              style: TextStyle(
                fontSize: 23,
                fontWeight: FontWeight.bold,
              ),
            ),

            const SizedBox(height: 20),

            // INPUT ANGKA PERTAMA
            TextField(
              controller: angka1,
              keyboardType: const TextInputType.numberWithOptions(
                decimal: true,
                signed: true,
              ),
              decoration: const InputDecoration(
                labelText: 'Angka Pertama',
                border: OutlineInputBorder(),
                prefixIcon: Icon(Icons.looks_one),
              ),
            ),

            const SizedBox(height: 15),

            // PILIH OPERASI
            DropdownButtonFormField<String>(
              value: operasi,
              decoration: const InputDecoration(
                labelText: 'Pilih Operasi',
                border: OutlineInputBorder(),
              ),

              items: const [
                DropdownMenuItem(
                  value: '+',
                  child: Text('Penjumlahan (+)'),
                ),
                DropdownMenuItem(
                  value: '-',
                  child: Text('Pengurangan (-)'),
                ),
                DropdownMenuItem(
                  value: '×',
                  child: Text('Perkalian (×)'),
                ),
                DropdownMenuItem(
                  value: '÷',
                  child: Text('Pembagian (÷)'),
                ),
              ],

              onChanged: (value) {
                setState(() {
                  operasi = value!;
                });
              },
            ),

            const SizedBox(height: 15),

            // INPUT ANGKA KEDUA
            TextField(
              controller: angka2,
              keyboardType: const TextInputType.numberWithOptions(
                decimal: true,
                signed: true,
              ),
              decoration: const InputDecoration(
                labelText: 'Angka Kedua',
                border: OutlineInputBorder(),
                prefixIcon: Icon(Icons.looks_two),
              ),
            ),

            const SizedBox(height: 25),

            // TOMBOL HITUNG
            ElevatedButton.icon(
              onPressed: hitung,
              icon: const Icon(Icons.calculate),
              label: const Text('HITUNG'),
              style: ElevatedButton.styleFrom(
                backgroundColor: Colors.blue,
                foregroundColor: Colors.white,
                padding: const EdgeInsets.all(16),
              ),
            ),

            const SizedBox(height: 12),

            // TOMBOL RESET
            OutlinedButton.icon(
              onPressed: reset,
              icon: const Icon(Icons.refresh),
              label: const Text('RESET'),
              style: OutlinedButton.styleFrom(
                padding: const EdgeInsets.all(16),
              ),
            ),

            const SizedBox(height: 25),

            // HASIL
            Card(
              color: Colors.green.shade50,
              child: Padding(
                padding: const EdgeInsets.all(20),

                child: Column(
                  children: [
                    const Text(
                      'HASIL PERHITUNGAN',
                      style: TextStyle(
                        fontWeight: FontWeight.bold,
                        fontSize: 18,
                      ),
                    ),

                    const SizedBox(height: 15),

                    Text(
                      hasil,
                      textAlign: TextAlign.center,
                      style: const TextStyle(
                        fontSize: 25,
                        fontWeight: FontWeight.bold,
                        color: Colors.green,
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
