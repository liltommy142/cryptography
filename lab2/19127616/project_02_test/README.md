# Kiểm thử Lab 02

Cần Go 1.26 trở lên. Chạy từ thư mục này trên macOS hoặc Linux:

```sh
go test -v ./...
go test -race ./...
sh cli_smoke.sh
```

Bộ kiểm thử Go dùng HTTP trên cổng loopback do hệ điều hành cấp, tệp dữ liệu tạm và đồng hồ có thể dịch chuyển để kiểm tra hết hạn mà không phải đợi. Kịch bản shell biên dịch CLI thật, mở server trong thư mục tạm và chạy luồng Alice → Bob. Các tài khoản và tệp mẫu chỉ tồn tại trong lần kiểm thử.

Các ca hồi quy kiểm tra server từ chối mở đồng thời cùng tệp dữ liệu, ghi chú còn đọc được sau khi mở lại, quyền truy cập hồ sơ khóa trên POSIX và phản hồi HTTP `401` của server khi dùng token đã đăng xuất.
