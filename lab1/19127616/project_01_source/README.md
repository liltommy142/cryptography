# Lab 01 — Số nguyên tố và trao đổi khóa Diffie–Hellman

Bài này mô phỏng trao đổi khóa giữa Alice và Bob bằng C++14. Chương trình sinh số nguyên tố `p`, chọn `g`, tạo khóa riêng cho hai bên rồi kiểm tra xem hai bí mật chung có bằng nhau không.

Phần xử lý số lớn, lũy thừa mô-đun và kiểm tra Miller–Rabin được cài trong thư mục `src`. Phần SHAKE128 dùng thư viện có sẵn trong mã mẫu của bài lab.

## Chạy trên Linux hoặc WSL

Cần có GCC và GNU Make. Mở terminal trong thư mục `project_01_source`, sau đó chạy:

```sh
make run-dh
make run-dh BITS=513
make run-prng
```

## Windows với GCC (MSYS2 UCRT64)

Mở PowerShell trong thư mục `project_01_source`. Nếu cài MSYS2 ở `C:\msys64`, chạy các lệnh sau:

```powershell
$env:Path = "C:\msys64\ucrt64\bin;$env:Path"
g++ -std=c++14 -O2 -Ilib/fips202 src/main_dh.cpp src/dh.cpp src/big_uint.cpp lib/fips202/prng.cpp lib/fips202/fips202.c -lbcrypt -o dh.exe
.\dh.exe
.\dh.exe 513
```

Lệnh cuối chạy với `p` dài 513 bit. Nếu MSYS2 nằm ở chỗ khác thì sửa lại đường dẫn ở dòng đầu.

Để chạy riêng phần thử sinh số ngẫu nhiên:

```powershell
g++ -std=c++14 -O2 -Ilib/fips202 src/main_prng.cpp lib/fips202/prng.cpp lib/fips202/fips202.c -lbcrypt -o prng.exe
.\prng.exe
```

Nếu terminal MSYS2 UCRT64 đã có GNU Make thì có thể dùng các lệnh `make` ở trên. Makefile đã thêm `-lbcrypt` cho bản Windows.

## Windows với Zig 0.14.1

Nếu dùng Zig, chạy các lệnh sau trong thư mục `project_01_source`:

```powershell
zig c++ -std=c++14 -O2 -Ilib/fips202 src/main_dh.cpp src/dh.cpp src/big_uint.cpp lib/fips202/prng.cpp -x c++ lib/fips202/fips202.c -lbcrypt -o dh.exe
.\dh.exe
.\dh.exe 513
```

## Đổi số bit và xem kết quả

Không truyền tham số thì chương trình dùng 512 bit. Có thể đổi trong khoảng 512 đến 4096 bằng `make run-dh BITS=513` hoặc `.\dh.exe 513` trên Windows. Quá trình sinh safe prime phải thử nhiều số nên mỗi lần chạy có thể mất thời gian khác nhau.

Chương trình DH lấy seed từ hệ điều hành. Riêng demo PRNG dùng seed cố định để dễ kiểm tra lại kết quả.

Kết quả in ra gồm `p`, `g`, `A`, `B`, bí mật chung của Alice và Bob, cùng thời gian sinh `p`. Dòng `Shared secrets match: yes` cho biết hai bên tính ra cùng một giá trị.

Mã thoát là 0 nếu hai kết quả bằng nhau, 1 nếu khác nhau và 2 nếu có lỗi tham số hoặc lỗi khi chạy.

## Các file chính

- `src/big_uint.h`, `src/big_uint.cpp`: lưu số lớn bằng mảng các phần tử 32 bit, cài các phép toán và phép nhân Montgomery.
- `src/dh.h`, `src/dh.cpp`: tính lũy thừa mô-đun, kiểm tra Miller–Rabin, sinh safe prime, khóa riêng và tìm `g`.
- `src/main_dh.cpp`: chạy các bước trao đổi khóa của Alice và Bob trong cùng một chương trình.
- `src/main_prng.cpp`: thử lấy số ngẫu nhiên 16, 32 và 64 bit từ PRNG.
