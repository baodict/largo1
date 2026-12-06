# largo1

Ứng dụng Laravel Go 0.2 sử dụng Go 1.27, PostgreSQL và giao diện HTML. Cho phép đăng ký, đăng nhập và quản trị danh sách thành viên.

## Chạy bằng Docker

1. Tạo `.env` từ `.env.example`. Đặt `APP_KEY` là `base64:` theo sau bởi 32 byte ngẫu nhiên mã hóa base64, đặt `DB_PASSWORD` là mật khẩu ngẫu nhiên chỉ chứa chữ và số, và đặt `APP_URL` theo địa chỉ truy cập (ví dụ `http://localhost:8088`). Giữ các giá trị này khi khởi động lại.
2. Chạy `docker compose up -d --build`. Migrations được chạy tự động khi ứng dụng khởi động. Mở cổng 8088 tại máy chủ nếu cần truy cập từ xa.
3. Đăng ký một tài khoản, sau đó cấp quyền quản trị bằng `docker compose exec app ./largo1 members:promote email@example.com`.

PostgreSQL và thư mục lưu trữ có volume riêng. Không chạy `docker compose down -v` nếu cần giữ dữ liệu. Việc đăng ký công khai không cấp quyền quản trị.

## Kiểm thử

Với Go 1.27 và PostgreSQL có quyền tạo database kiểm thử, cấu hình `DATABASE_URL` trỏ đến PostgreSQL rồi chạy `go test ./...`. Ví dụ `DATABASE_URL='postgres://largo1:password@127.0.0.1:5432/largo1?sslmode=disable' go test ./...`.
