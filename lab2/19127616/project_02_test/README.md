# Kiểm thử Lab 02

Dùng Go 1.26.12 hoặc mới hơn. Mở terminal tại thư mục `project_02_test`.

## Windows PowerShell

```powershell
go test -count=1 -v ./...
go vet ./...
powershell -NoProfile -ExecutionPolicy Bypass -File .\cli_smoke.ps1
```

PowerShell script dùng hai tài khoản thử và một thư mục tạm. Script kiểm tra hồ sơ mặc định dưới `LOCALAPPDATA` tạm, tên tệp Unicode dài hơn 255 byte UTF-8, và luồng tải lên, tải xuống, chia sẻ, thu hồi. Nếu sandbox chặn hard link, chạy bộ kiểm thử trong PowerShell thông thường trên ổ NTFS.

## macOS và Linux

```sh
go test -count=1 -v ./...
go test -race ./...
go vet ./...
sh cli_smoke.sh
```

## Bộ test Go kiểm tra gì?

- Đăng ký và đăng nhập, từ chối thông tin sai, hết hạn phiên, đăng xuất.
- Tệp tải về khớp tệp gốc. Dữ liệu hoặc khóa sai bị từ chối.
- URL đúng người nhận, hết hạn hoặc bị thu hồi. Đồng hồ trong test có thể dịch chuyển nên không cần chờ thật.
- Tệp rỗng, tệp đúng 4 MiB và tệp vượt giới hạn. Dữ liệu còn đọc được sau khi server khởi động lại.
- Nhiều lượt tải lên đồng thời, từ chối mở trùng tệp dữ liệu và giữ dữ liệu cũ khi ghi lỗi.
