# Backend auth contract for `kama-frontend-auth-lite`

## Why this reference exists
The course documents still describe an SMS-based auth flow, but the current backend code in this repo has been simplified. When there is a conflict, use the **current backend code** as the implementation target.

## Repo evidence
- Course docs still describe:
  - password login in `study/KamaChat（Go）/5、前端开发.md`
  - send-SMS flow in `study/KamaChat（Go）/5、前端开发.md`
  - register-with-sms-code in `study/KamaChat（Go）/5、前端开发.md`
  - SMS login in `study/KamaChat（Go）/5、前端开发.md`
- Actual backend routes are in `internal/https_server/https_server.go`:
  - `POST /login`
  - `POST /register`
  - `POST /sendSmsCode`
- Actual request DTOs are in:
  - `internal/dto/request/login_request.go`
  - `internal/dto/request/register_request.go`
  - `internal/dto/request/send_sms_code_request.go`
- Current auth service behavior is in `internal/service/gorm/user_info_service.go`:
  - `Register` only checks duplicate telephone and creates the user
  - `SendSmsCode` returns a disabled-service warning
  - there is no SMS login implementation

## Frontend impact summary
- Keep: telephone + password login
- Keep: nickname + telephone + password register
- Remove: SMS login page, route, API call, and navigation entry
- Remove or downgrade: send-code UI
- Important mismatch to fix: older frontend code may still call `/user/sendSmsCode` or `/user/smsLogin`, but the backend now exposes `/sendSmsCode` and no SMS login API
