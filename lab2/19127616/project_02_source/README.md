# Lab 02 — Ứng dụng chia sẻ ghi chú

Ứng dụng chạy bằng dòng lệnh. Bạn có thể chạy server và thử hai tài khoản ngay trên cùng một máy macOS hoặc Linux. Mỗi ghi chú là một tệp bất kỳ, tối đa 4 MiB.

## 1. Cài Go

Cài **Go 1.26 trở lên**, rồi mở một cửa sổ Terminal mới và kiểm tra bằng lệnh sau. [Hướng dẫn cài Go chính thức](https://go.dev/doc/install)

```sh
go version
```

## 2. Tạo chương trình `lab02-notes`

Mở Terminal tại thư mục **`project_02_source`**, cùng chỗ với file `go.mod` và README này. Chạy hai lệnh sau. Lần đầu biên dịch cần mạng để Go tải các thư viện.

```sh
go build -o lab02-notes ./cmd/notes
./lab02-notes help
```

Lệnh `go build` tạo file chạy tên `lab02-notes` ngay trong thư mục hiện tại. Khi đứng trong thư mục này, dùng `./lab02-notes`. Nếu muốn gõ `lab02-notes` từ thư mục khác, xem phần [Cài lệnh vào tài khoản của bạn](#cài-lệnh-vào-tài-khoản-của-bạn) ở cuối README.

## 3. Bật server

Chạy lệnh sau trong cửa sổ Terminal thứ nhất, vẫn tại `project_02_source`.

```sh
./lab02-notes serve -db server.json
```

Khi thấy dòng `Listening at http://127.0.0.1:8080`, giữ cửa sổ đó mở và chuyển sang Terminal thứ hai để dùng client. Muốn tắt server, quay lại cửa sổ thứ nhất và nhấn `Ctrl+C`.

Nếu cổng 8080 đang được dùng, thêm `-listen 127.0.0.1:8081` vào lệnh `serve`. Khi đó, thêm `-server http://127.0.0.1:8081` trước `-profile` trong hai dòng định nghĩa `alice` và `bob` bên dưới. Dùng hồ sơ riêng cho địa chỉ mới vì mỗi hồ sơ được gắn với địa chỉ server lúc tạo.

## 4. Thử với Alice và Bob

Mở Terminal thứ hai tại cùng thư mục `project_02_source`. Hai hàm dưới đây giúp gọi client với hai hồ sơ riêng. Chạy các bước demo trong cùng cửa sổ này để giữ các biến `NOTE_ID` và `LINK`.

```sh
alice() { ./lab02-notes -profile alice.json "$@"; }
bob()   { ./lab02-notes -profile bob.json "$@"; }

alice register alice
bob register bob
alice login alice
bob login bob
```

Mỗi lệnh trên hỏi mật khẩu và ẩn ký tự khi nhập. Dùng mật khẩu dài ít nhất 12 byte. Khi thử lại với cùng cơ sở dữ liệu, chạy hai lệnh `login` với mật khẩu đã đăng ký và dùng lại các file hồ sơ cũ.

### Tải lên và chia sẻ

Các lệnh dưới đây lưu tệp mẫu và tệp tải về trong một thư mục tạm mới.

```sh
DEMO_DIR=$(mktemp -d)
printf 'Noi dung ghi chu\n' > "$DEMO_DIR/ghi-chu.txt"
NOTE_ID=$(alice upload "$DEMO_DIR/ghi-chu.txt")
alice list
alice download "$NOTE_ID" "$DEMO_DIR/ban-cua-alice.txt"

BOB_KEY=$(bob key)
ALICE_KEY=$(alice key)
LINK=$(alice share "$NOTE_ID" bob "$BOB_KEY" 15m)
printf '%s\n' "$LINK"

bob receive "$LINK" alice "$ALICE_KEY" "$DEMO_DIR/ban-cua-bob.txt"
cmp "$DEMO_DIR/ghi-chu.txt" "$DEMO_DIR/ban-cua-bob.txt"
```

Nếu hai tệp giống nhau, `cmp` kết thúc mà không in gì. Dùng `printf '%s\n' "$DEMO_DIR"` để xem đường dẫn thư mục chứa các tệp demo. Với tệp tự chọn, lệnh tải xuống báo lỗi nếu tệp đích đã tồn tại.

Trong demo, hai khóa công khai được lấy ngay trong cùng cửa sổ. Khi dùng hai terminal riêng, Bob gửi khóa công khai cho Alice qua một kênh đã xác minh danh tính. Alice gửi URL và khóa công khai của mình cho Bob qua kênh đó. Bob mở URL bằng lệnh `receive` sau khi đăng nhập đúng tài khoản.

### Thu hồi liên kết và xóa ghi chú

```sh
alice list
alice revoke "${LINK##*/}"
alice delete "$NOTE_ID"
alice logout
bob logout
```

`${LINK##*/}` lấy ID chia sẻ từ phần cuối URL. `list` cũng hiển thị ID chia sẻ và giờ hết hạn theo UTC. Thu hồi hoặc hết hạn sẽ chặn lượt tải mới. Xóa ghi chú hủy các liên kết của ghi chú đó. Bản rõ đã tải vẫn nằm ở máy người nhận.

## Dữ liệu và khóa

- `server.json` lưu bản băm mật khẩu có salt, bản mã và thông tin quản lý ghi chú. Token có hạn 8 giờ, và server giữ bản băm của token trong RAM. Khi server khởi động lại, đăng nhập lại để lấy phiên mới.
- `alice.json` và `bob.json` là các hồ sơ riêng chứa khóa và token của mỗi client. Trên POSIX, client tạo hồ sơ với quyền `0600` và từ chối mở nếu nhóm hoặc người dùng khác được cấp quyền. Cần giữ hồ sơ gốc để đọc lại ghi chú cũ.
- Server chỉ lắng nghe trên địa chỉ loopback. File `server.json.lock` giúp một tệp dữ liệu chỉ được mở bởi một tiến trình server tại một thời điểm.
- Thư mục `project_02_test` nằm cùng cấp với `project_02_source`. Xem README trong thư mục đó để chạy bộ kiểm thử.

## Cài lệnh vào tài khoản của bạn

Sau bước biên dịch, nếu muốn gọi chương trình từ thư mục khác, chạy các lệnh này tại `project_02_source`:

```sh
mkdir -p "$HOME/.local/bin"
install -m 755 ./lab02-notes "$HOME/.local/bin/lab02-notes"
"$HOME/.local/bin/lab02-notes" help
```

Nếu `$HOME/.local/bin` đã nằm trong `PATH`, bạn có thể gõ thẳng `lab02-notes help`. Nếu chưa, dùng đường dẫn đầy đủ như lệnh cuối ở trên.

### Mở lại bản đã triển khai trên macOS

Nếu bản cài trước đó lưu dữ liệu trong `Library/Application Support/Lab02`, dùng đường dẫn này để mở lại đúng tệp dữ liệu thay vì tạo một tệp mới trong thư mục hiện tại:

```sh
"$HOME/.local/bin/lab02-notes" serve -db "$HOME/Library/Application Support/Lab02/data/server.json"
```

Với client, trỏ `-profile` đến tệp hồ sơ đã dùng trong thư mục `$HOME/Library/Application Support/Lab02/profiles`. Nhấn `Ctrl+C` trong cửa sổ server để tắt.
