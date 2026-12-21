# Inverted pyramid (Lauren Tan / poteto) và demo Go

## Nghiên cứu

Nguồn gốc: talk "All Code Is Slop (Except Mine)" của Lauren Tan (@poteto), AI Engineer CODE, 2026-11. Ý chính: khi agent sai, **sửa ở tầng cao nhất có thể**; prose (rules/AGENTS.md) là tầng cuối, chỉ cho phần cần phán đoán.

Các tầng (rộng nhất = đầu tư nhiều nhất):

| # | Tầng | Nội dung |
|---|------|----------|
| 1 | Codebase | API design, architecture, refactor; code là input lớn nhất của agent, workaround để lại sẽ bị copy |
| 2 | Static analysis | lint, type, compiler, tests, CI |
| 3 | Verification | chạy thật (runtime), formal methods (TLA+, Lean), fuzzing |
| 4 | Prose | rules, skills, AGENTS.md |
| 5 | Human review | đắt nhất |

Quy trình khi agent lặp lỗi: (1) biến thành check xác định? (2) đổi design để không thể viết sai? (3) chỉ khi cả hai không được mới thêm rule; (4) dọn ví dụ cũ. Lỗi lặp 2 lần mới đáng tạo check.

Độ tin cậy nguồn: toàn bộ là nguồn thứ cấp, chưa có transcript chính thức.
- Số tầng không thống nhất: poteto.fyi tóm 4 tầng, GitHub note của xavxyz và bài của Paul Kuo ghi 5 (tách verification). Bản tháng 10 có 4 tầng, bản tháng 11 thêm verification.
- Vị trí prose mâu thuẫn nội bộ trên poteto.fyi ("top layer" vs "last"); demo theo thứ tự trên.
- Số liệu (3,000 PR/tháng, ~0.5% revert) tự báo cáo, chưa kiểm chứng độc lập.

Nguồn:
- https://poteto.fyi/en/interviews/all-code-is-slop-except-mine-lauren-tan-spacexsi/
- https://github.com/xavxyz/zettelkasten/issues/3
- https://paulkuo.tw/en/articles/agent-mistakes-into-checks/
- https://ai.engineer/talks/O_zcc6Xl12g-all-code-is-slop-except-mine (chưa đọc trực tiếp)

## Demo: ánh xạ vào code

Stack: Go 1.27.5, Fiber v3, sqlc (pgx/v5), Postgres 17, urfave/cli v3, godotenv.

| Tầng | Trong repo |
|------|-----------|
| 1 Codebase | `modules/{user,project,task,comment}/{domain,application,infrastructure}`, `cmd/handlers`; quan hệ nằm ở DB, các module không import nhau: 1 project - n tasks (FK `ON DELETE CASCADE`), project - user n:m (`project_members`), mỗi task giao cho đúng 1 user và user đó phải là thành viên project (FK ghép `tasks(project_id, assignee_id)`, ghi chú: DB tự ép luật này nên không cần prose); comment: tác giả phải là thành viên project của task (FK ghép `comments(project_id, author_id)`), gỡ thành viên thì comment còn lại với `author_id` null (`ON DELETE SET NULL (author_id)`), xoá task hoặc project thì xoá comment; sqlc (schema đọc từ goose migrations) sinh query có kiểu nên SQL sai không biên dịch được; `ParseStatus`/`NormalizeTitle` làm input sai không đi vào repo |
| 2 Static | `golangci-lint` (`.golangci.yml`): depguard ép luật phụ thuộc hướng vào trong và cô lập module, forbidigo cấm print ngoài `cmd/`, errcheck/staticcheck/revive; `sqlc generate` kiểm schema/query; `CHECK` constraint trong migration |
| 3 Verification | test integration cho repository (`-tags integration`) và test e2e (`e2e/`, `-tags e2e`) chạy app thật qua HTTP; cả hai dùng Postgres dùng-một-lần do testcontainers khởi động và goose migrate, nên mỗi test có DB sạch, không cần dọn dữ liệu |
| 4 Prose | chỉ file này |

Ghi chú: luật layer trước đây nằm trong `arch_test.go` (dùng `go list -deps`), nay chuyển sang depguard vì dùng chung một công cụ lint và thông báo lỗi kèm hướng dẫn cách sửa. depguard chỉ kiểm import trực tiếp; `domain/interfaces` được phép dùng `application/dto` vì service port cần DTO.

## Chạy

Xem `make help` và README. `make check` cho lint + unit test; `make test-integration`, `make test-e2e`, `make test-all` cần Docker (testcontainers). Danh sách endpoint ở README.
