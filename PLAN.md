# Kế hoạch phát triển: Ma Sói LAN (`werewolf-on-lan`)

Ứng dụng chơi Ma Sói nhiều người qua mạng LAN nội bộ, đóng gói thành **1 file thực thi Windows `.exe` duy nhất** bằng Go (`//go:embed`), không dùng CDN, chạy offline hoàn toàn và tối ưu giao diện cho điện thoại.

---

## 1. Kiến trúc & Tech Stack

- **Backend:** Go (`net/http` + `github.com/gorilla/websocket`), mô hình **Server-Authoritative** (toàn bộ state, timer, logic đêm/ngày và phân quyền dữ liệu nằm trên server).
- **Frontend:** HTML / CSS / Vanilla JS nhúng trực tiếp vào binary qua `//go:embed` (zero-CDN, Dark Mode mặc định, thiết kế Mobile-first).
- **Kết nối LAN:** Khi chạy `werewolf-lan.exe`, server tự phát hiện IP LAN nội bộ, mở trình duyệt trang Host và hiển thị **mã QR Code** để người chơi quét vào phòng ngay.
- **Bảo mật dữ liệu (Chống xem trộm):** Server lọc JSON theo từng `player_id` trước khi gửi qua WebSocket; client chỉ nhận đúng thông tin vai trò của mình được phép thấy.
- **Reconnect ổn định:** Lưu `player_id` và `session_token` trong `localStorage` để điện thoại tắt màn hình hoặc tải lại trang vẫn nối lại đúng vai trò và trạng thái đang chơi.
- **Âm thanh:** Dùng Web Audio API tổng hợp hiệu ứng (tiếng sói hú, tiếng trống, chuông báo sáng) phát tại máy Host; điện thoại người chơi rung nhẹ (`navigator.vibrate`) khi tới lượt thao tác.

---

## 2. Chế độ Quản trò (GM Mode)

Host chọn ngay tại sảnh chờ trước khi bắt đầu ván:

1. **Tự động quản trò (`auto_gm`):**
   - Host tham gia chơi như người chơi bình thường.
   - Server tự điều phối chuyển pha Đêm/Ngày, đếm ngược, xử lý thứ tự kỹ năng, công bố kết quả và phát âm thanh chuyển pha.
   - Host vẫn có quyền điều hành cơ bản: tạm dừng, +30s thảo luận, bỏ qua bộ đếm khi mọi người đã xong, đá người AFK.
2. **Quản trò người (`human_gm`):**
   - Host đứng ngoài không nhận vai trò.
   - Có bảng điều khiển GM chuyên biệt: thấy toàn bộ vai trò, xem real-time lựa chọn của từng vai trong đêm, bấm gọi từng vai thức dậy/đi ngủ thủ công, cho phép chỉnh sửa kết quả đêm hoặc chuyển pha theo nhịp thực tế của nhóm.

---

## 3. Cửa chọn Chế độ chơi (Game Modes)

Giao diện sảnh chờ của Host hiển thị sẵn 5 thẻ chế độ chơi:

| Chế độ | Trạng thái | Mô tả |
| :--- | :--- | :--- |
| **Cơ bản** (`classic`) | **Sẵn sàng (v1)** | 6 vai trò cốt lõi (Dân làng, Ma Sói, Tiên tri, Bảo vệ, Phù thủy, Thợ săn), có preset tự cân bằng theo số người chơi (6–12 người) và chỉnh tay số lượng từng vai. |
| **Một đêm** (`one_night`) | *Đang xây dựng* | Biến thể chơi nhanh 1 đêm duy nhất (kiểu One Night Ultimate Werewolf), tráo/soi bài trong đêm và bỏ phiếu chốt thắng thua ngay ban ngày. |
| **Mở rộng** (`expansion`) | *Đang xây dựng* | Bổ sung các vai nâng cao (Sói Nguyền, Sói Con, Bán Sói, Cupid, Già Làng, Thị Trưởng...) cho nhóm đông. |
| **Làng điên** (`chaos`) | *Đang xây dựng* | Biến thể hỗn loạn nhiều phe thứ 3 và tương tác bất ngờ (Kẻ Chán Đời, Cupid, nhiều vai chức năng). |
| **Ẩn vai** (`hidden_roles`) | *Đang xây dựng* | Biến thể chơi ẩn thông tin vai trò / không công bố bộ vai trong ván. |

*(Các chế độ ở trạng thái "Đang xây dựng" hiển thị badge rõ ràng và khóa nút chọn để giữ cấu trúc mở rộng sẵn cho các bản sau.)*

---

## 4. Luật chơi Chế độ Cơ bản & Tùy chọn Luật nhóm (House Rules)

### 4.1. Các tùy chọn Luật nhóm (Host cấu hình trước khi bắt đầu)
- **Phù thủy thấy nạn nhân đã được Bảo vệ:**
  - `show_protected_target` (Mặc định): Phù thủy thấy rõ tên người bị Sói cắn đêm đó kể cả khi người đó đã được Bảo vệ.
  - `hide_protected_target`: Ẩn thông báo bị cắn nếu nạn nhân đã được Bảo vệ thành công.
- **Giới hạn bình Phù thủy trong 1 đêm:**
  - `one_potion_per_night` (Mặc định): Không được dùng cả Bình Cứu và Bình Độc trong cùng 1 đêm.
  - `both_potions_per_night`: Cho phép dùng cả 2 bình trong cùng 1 đêm.
- **Lật vai trò khi có người chết:**
  - `hidden_on_death` (Mặc định): Chỉ thông báo đã chết, giữ kín vai trò tới cuối ván (chuẩn chơi kín).
  - `reveal_on_death`: Lật công khai vai trò ngay khi chết (ban đêm hoặc bị treo cổ).

### 4.2. Luật nền mặc định (Chế độ Cơ bản)
- **Thứ tự pha Đêm:** Bảo vệ → Ma Sói → Phù thủy → Tiên tri.
- **Bảo vệ (Bodyguard):** Được tự bảo vệ bản thân; không được bảo vệ cùng 1 người trong 2 đêm liên tiếp. Nếu Bảo vệ và Phù thủy cùng cứu 1 người, người đó vẫn sống.
- **Ma Sói (Werewolf):** Thấy đồng đội, cùng biểu quyết chọn 1 mục tiêu mỗi đêm (đồng bộ real-time).
- **Phù thủy (Witch):** Có 1 Bình Cứu và 1 Bình Độc cho cả ván; mặc định được tự cứu bản thân ở đêm đầu tiên.
- **Tiên tri (Seer):** Soi 1 người mỗi đêm, nhận kết quả `Phe Sói` hoặc `Phe Dân`.
- **Thợ săn (Hunter):** Khi bị Sói cắn hoặc bị dân treo cổ được chọn bắn kéo theo 1 người; nếu bị Phù thủy đầu độc thì không được bắn.
- **Ban ngày & Bỏ phiếu:** Đếm ngược thảo luận trực tiếp; bỏ phiếu công khai real-time; hòa phiếu thì không ai bị treo cổ.
- **Điều kiện thắng:** Phe Dân thắng khi không còn Ma Sói nào sống; Phe Sói thắng khi số Ma Sói còn sống ≥ số Phe Dân còn sống.

---

## 5. Trải nghiệm thực tế khi chơi LAN

- **Che bài kín (Role Reveal):** Mặc định che vai trò, yêu cầu **chạm và giữ** để xem nhằm tránh người ngồi cạnh liếc thấy.
- **Chống lộ thao tác ban đêm:** Giao diện Dark Mode đồng nhất; có tùy chọn bật thao tác giả cho Dân làng vào ban đêm để mọi người đều chạm màn hình giống nhau.
- **Hồn ma (Spectator):** Người đã chết chuyển sang chế độ theo dõi ván đấu (không thể vote/hành động).
- **Tổng kết cuối ván:** Lật toàn bộ vai trò, hiển thị **Nhật ký từng đêm** (Sói cắn ai, Bảo vệ ai, Phù thủy cứu/độc ai, Tiên tri soi ai) và nút **Chơi ván mới** giữ nguyên phòng và tên người chơi.

---

## 6. Cấu trúc thư mục dự án

```text
C:\Projects\werewolf-on-lan\
├── PLAN.md
├── go.mod
├── main.go                 # HTTP/WS server, //go:embed, in IP LAN & mở trình duyệt Host
├── internal/
│   ├── game/
│   │   ├── config.go       # GameMode, GMMode, HouseRules, preset vai trò
│   │   ├── state.go        # Room, Player, Role, Phase, NightActions, GameLog
│   │   ├── engine.go       # State machine Đêm/Ngày cho cả Auto-GM và Human-GM
│   │   └── view.go         # Lọc state theo từng player / GM (chống lộ bài)
│   └── hub/
│       ├── hub.go          # Quản lý kết nối WebSocket, reconnect, broadcast
│       └── client.go       # Đọc/ghi message từng client
└── web/                    # Nhúng qua //go:embed (zero-CDN)
    ├── index.html          # SPA cho Host, GM và Player
    ├── style.css           # Dark mode, mobile-first
    └── app.js              # WS client, QR Code, UI từng pha, Web Audio API SFX
```

---

## 7. Lộ trình triển khai

1. **Milestone 1 — Khung mạng LAN & Sảnh chờ (Lobby):**
   - Khởi tạo Go module, WebSocket hub, reconnect bằng `localStorage`.
   - Giao diện Host chọn Chế độ Quản trò (`Auto-GM` / `Human-GM`), chọn Chế độ chơi (`Cơ bản` + 4 thẻ `Đang xây dựng`: `Một đêm`, `Mở rộng`, `Làng điên`, `Ẩn vai`), bảng tùy chọn Luật nhóm, chỉnh vai trò và QR Code vào phòng.
2. **Milestone 2 — Core Engine & 6 vai cơ bản:**
   - State machine đầy đủ cho cả `Auto-GM` và `Human-GM`.
   - Xử lý trọn vẹn 3 tùy chọn Luật nhóm (Phù thủy thấy/ẩn người được Bảo vệ, giới hạn 1 hay 2 bình/đêm, lật/ẩn vai khi chết).
   - Cơ chế lọc dữ liệu chống xem trộm, bắn Thợ săn, bỏ phiếu treo cổ và xét điều kiện thắng.
3. **Milestone 3 — UX thực tế & Âm thanh:**
   - Màn hình chạm-và-giữ xem bài, bảng chiếu màn hình Host, hiệu ứng âm thanh Web Audio API, rung nhẹ điện thoại, nhật ký cuối ván và reset ván mới.
4. **Milestone 4 — Đóng gói & Kiểm thử:**
   - Build `werewolf-lan.exe`, test nhiều client đồng thời trên trình duyệt/điện thoại (cả Auto-GM và Human-GM), rà soát edge cases (mất mạng giữa đêm, hòa phiếu, Thợ săn bắn Sói cuối).
