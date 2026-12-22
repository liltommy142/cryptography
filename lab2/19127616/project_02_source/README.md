# Lab 02 — Chia sẻ ghi chú

Chương trình chạy trên cùng một máy. Alice có thể gửi một tệp cho Bob qua URL có hạn. Client mã hóa nội dung trước khi gửi, còn server kiểm tra ai được tải và đến lúc nào. Mỗi tệp tối đa 4 MiB.

## Chạy trên Windows

Cài [Go 1.26.12 hoặc mới hơn](https://go.dev/dl/). Mở PowerShell tại thư mục `project_02_source`, nơi có `go.mod`. Lần build đầu cần mạng để tải thư viện.

**Terminal 1 — mở server**

```powershell
go build -o lab02-notes.exe ./cmd/notes
$dataDir = Join-Path $env:LOCALAPPDATA 'Lab02'
New-Item -ItemType Directory -Path $dataDir -Force | Out-Null
.\lab02-notes.exe serve -db (Join-Path $dataDir 'server.json')
```

**Terminal 2 — tạo hai tài khoản**

```powershell
$dataDir = Join-Path $env:LOCALAPPDATA 'Lab02'
function alice { & .\lab02-notes.exe -profile (Join-Path $dataDir 'alice.json') @args }
function bob   { & .\lab02-notes.exe -profile (Join-Path $dataDir 'bob.json') @args }

alice register alice
bob register bob
alice login alice
bob login bob
```

Nhập mật khẩu khi chương trình hỏi. Dùng ít nhất 12 byte cho mỗi mật khẩu. Nếu tài khoản đã có từ lần chạy trước, bắt đầu từ `login`.

**Terminal 2 — chia sẻ tệp và kiểm tra**

```powershell
$demoDir = Join-Path ([IO.Path]::GetTempPath()) ('Lab02-' + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $demoDir | Out-Null
$inputFile = Join-Path $demoDir 'ghi-chu.txt'
$outputFile = Join-Path $demoDir 'bob-nhan.txt'
Set-Content -LiteralPath $inputFile -Value 'Ghi chu thu nghiem' -Encoding ASCII

$noteId = alice upload $inputFile
alice list
$bobKey = bob key
$aliceKey = alice key
$link = alice share $noteId bob $bobKey 15m
bob receive $link alice $aliceKey $outputFile
(Get-FileHash -LiteralPath $inputFile).Hash -eq (Get-FileHash -LiteralPath $outputFile).Hash
```

Hai tệp giống nhau thì PowerShell in `True`. Để thử thu hồi và dọn ghi chú trên server, chạy:

```powershell
alice revoke (($link -split '/')[-1])
alice delete $noteId
alice logout
bob logout
```

## Chạy trên macOS hoặc Linux

Cũng dùng Go 1.26.12 hoặc mới hơn. Từ `project_02_source`, mở hai terminal.

**Terminal 1**

```sh
go build -o lab02-notes ./cmd/notes
mkdir -p "$HOME/.lab02"
chmod 700 "$HOME/.lab02"
./lab02-notes serve -db "$HOME/.lab02/server.json"
```

**Terminal 2**

```sh
alice() { ./lab02-notes -profile "$HOME/.lab02/alice.json" "$@"; }
bob()   { ./lab02-notes -profile "$HOME/.lab02/bob.json" "$@"; }

alice register alice
bob register bob
alice login alice
bob login bob

demo_dir=$(mktemp -d)
printf 'Ghi chu thu nghiem\n' > "$demo_dir/ghi-chu.txt"
note_id=$(alice upload "$demo_dir/ghi-chu.txt")
alice list
bob_key=$(bob key)
alice_key=$(alice key)
link=$(alice share "$note_id" bob "$bob_key" 15m)
bob receive "$link" alice "$alice_key" "$demo_dir/bob-nhan.txt"
cmp "$demo_dir/ghi-chu.txt" "$demo_dir/bob-nhan.txt"

alice revoke "${link##*/}"
alice delete "$note_id"
alice logout
bob logout
```

`cmp` không in gì nếu nội dung hai tệp giống nhau.

## Những chỗ dễ nhầm khi chạy

- `download ID OUTPUT` dùng cho ghi chú của chính mình. `receive URL SENDER SENDER_PUBLIC_KEY OUTPUT` dùng để nhận tệp chia sẻ. Cả hai lệnh đều cần đường dẫn đích chưa tồn tại. Tên tệp tải lên được giới hạn ở 255 ký tự Unicode.
- Nếu bỏ qua `-profile`, Windows dùng `%LOCALAPPDATA%\Lab02\client.json`. macOS và Linux dùng `client.json` trong thư mục hiện tại. Trên Windows, với hồ sơ cũ có sẵn, dùng `-profile` trỏ đến hồ sơ đó để mở lại các ghi chú cũ. Khi tự chọn đường dẫn, lưu hồ sơ trong thư mục riêng của tài khoản trên hệ tệp hỗ trợ hard link, ví dụ NTFS.
- Hồ sơ chứa khóa dùng để mở tệp. Đăng xuất vẫn giữ khóa. Nếu mất hồ sơ, mật khẩu đăng nhập không khôi phục được khóa đó. Khi trao đổi khóa công khai ngoài buổi demo, kiểm tra đúng người gửi và người nhận qua một kênh đã tin cậy.
- Khi URL hết hạn hoặc bị thu hồi, server từ chối lượt tải mới. Người đã nhận tệp vẫn giữ bản đã lưu.
- Nếu cổng 8080 đang bận, thêm `-listen 127.0.0.1:8081` khi chạy server và `-server http://127.0.0.1:8081` vào lệnh client. Chọn hồ sơ riêng cho địa chỉ mới. Nhấn Ctrl+C ở terminal server để dừng.

Xem [cách chạy kiểm thử](../project_02_test/README.md) hoặc dùng lệnh `help` để xem danh sách lệnh của chương trình.
