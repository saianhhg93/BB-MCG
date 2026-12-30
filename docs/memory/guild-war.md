# Bang Hội Chiến (`FIX_96`)

Báo danh thứ tư và thứ năm, ghép cặp 0:00 thứ sáu, giao chiến 20:00 thứ sáu ở map 54 "Chiến Trường Bang Hội". Trận đánh là trận PvP đội thật (`StartTeamPVPBattle`).

## Mã nguồn

- `internal/domain/guildwar/war.go`: lịch, map, NPC, giới hạn.
- `internal/application/guildwar/`: `balance_m49.go` (toàn bộ số tự đặt), `service.go` (báo danh, ghép cặp, điểm hành động, phân thắng bại), `reward.go` (rương, thưởng an ủi, danh hiệu).
- `internal/presentation/rtmp/handlers/guildwar/`: `handler.go` (menu NPC), `field.go` (vào, rời, dọn người lạ, rớt mạng), `lifecycle.go` (nhịp 5 giây, phân thắng bại, rương), `fight.go` (tấn công, gục ngã), `reward.go`.
- `internal/infrastructure/persistence/postgres/guild_war_event_repository.go` và migration `20261229235929_fix96_guild_war.sql`: 4 bảng `player.guild_war_{registrations,matches,fighters,title_claims}`, 16 hàm `player.guild_war_*`. Mọi dòng gắn với ngày thứ sáu của trận.
- Móc nối: `pk.SetFieldWar` (nút PK ở map 54), `combat.SetPVPEndObserver` (hết trận PvP), `npc.SetGuildWar`, `npc.HealFree`, `guild.SetWarGate` (khóa thành viên), `guildwar.Sealed(54)` (dịch chuyển, hồi nhóm, theo dấu).

## Luật có nguồn (hướng dẫn sự kiện, mục 0904 của `help.xml` trong client)

- NPC `211` ở Đông Huyền Thành: bang chủ báo danh, bang cấp 2 trở lên, ngân sách trên 20.000.000, phí 3.000.000. Tối đa 16 bang, ghép hai bang liền nhau theo cấp, kinh nghiệm, dân số. Bang lẻ bị loại.
- 19:45–20:00 vào chiến trường qua NPC, đúng kênh của cặp. 20:00–20:50 giao chiến. 20:55 phân thắng bại. 21:00 đóng.
- 100 điểm hành động. Mỗi trận hai nhóm trưởng tốn 5, mỗi lần gục ngã mất 20. Hết điểm bị đưa ra ngoài.
- Thấp hơn nhóm trưởng đối phương từ 30 cấp thì không thể khiêu chiến. Gục ngã về căn cứ, bảo vệ 60 giây. NPC `388` trị thương miễn phí.
- Rớt mạng quá 3 phút hoặc sai kênh quá 3 phút thì mất tư cách. Rớt mạng giữa trận tính như gục ngã.
- Thắng: còn nhiều người hơn, rồi tổng điểm, rồi ngẫu nhiên. Một bên hết người thì thắng ngay, cả hai hết người thì hủy.
- Người còn ở lại của bang thắng mở 2 rương. Bên thua nhận thưởng tại NPC `211` trong 3 ngày, người tự ý rời đi không có thưởng.
- Bang thắng nhiều nhất tháng: bang chủ nhận danh hiệu `203`, thành viên `202`, nhận trong 3 ngày.

## Số tự đặt (không tìm thấy nguồn)

| Mục | Giá trị |
|---|---|
| Rương (mỗi lần mở) | 25 Thăng Tinh Thạch (hướng dẫn trong client nói tổng 50), thêm 1 món: Huy Chương Vàng ×2 30%, Thuốc Tăng Trưởng Pet Loại C ×3 30%, Túi Bảo Thạch Cao Cấp vật lý 12% / ma pháp 12%, Sách Huấn Luyện Pet Cao Cấp 10%, Túi Quà Công Chúa Ác Ma 5%, bản tím 1% |
| EXP, bạc, cống hiến mỗi rương | 100–300% mức EXP cơ bản theo cấp, 100% mức bạc cơ bản, 200 cống hiến |
| Thưởng an ủi | 400% EXP cơ bản, 100% bạc cơ bản, 100 cống hiến |
| EXP cho bang thắng | 50.000 × cấp bang |
| Thời hạn danh hiệu tháng | 30 ngày |
| Tầm tấn công | 300 điểm ảnh |
| Căn cứ và chỗ đặt 10 rương | Xem `balance_m49.go` |

## Cách làm khác hoặc bổ sung so với nguồn

- Mỗi cặp dùng một kênh đang mở, nên số bang tối đa là nhỏ hơn trong 16 và 2 × số kênh. Sandbox có 3 kênh: tối đa 6 bang.
- Bang không được ghép cặp nhận lại phí. Server tắt cả ngày thứ sáu tới sau 20:00 thì hủy tuần đó và hoàn mọi phí.
- Rời đi trước 20:00 được vào lại. Sau 20:00 thì không.
- Người của bang thắng nhưng đã hết điểm hoặc rớt mạng không mở được rương, được nhận thưởng an ủi.
- Bằng số trận thắng tháng thì bang thắng nhanh hơn đứng đầu. Người nhận danh hiệu phải vào bang trước trận cuối tháng.
- 19:45–21:00 thứ sáu bang có trận không thể nhận, mời ra, rời hoặc giải tán bang.
- Map 54 chặn PK ngẫu nhiên và hồi sinh tại chỗ, để không ai mất Hình Nhân hoặc vàng.
- Client Flash có bảng điểm `GuildwarScoreCanvas` nhưng không có callback nào cập nhật nó, nên điểm hành động báo bằng dòng thông báo. Không tìm thấy cách tô màu tên địch, ta.

## Điều cần nhớ

- Thời gian bảo vệ, thời gian rớt mạng và trận đang đánh nằm trong bộ nhớ. Khởi động lại giữa trận thì điểm và cặp đấu vẫn còn, ba thứ này tính lại từ đầu.
- Hết 20:50 không mở được trận mới. Trận đang đánh vẫn tiếp tục, gục ngã sau 20:50 không mất điểm.
- Hết 30 lượt mà chưa phân thắng bại thì không ai bị tính là gục ngã, trừ người đã hết máu.
- Bảng xếp hạng thắng (`getGuildWarRank`) nhận kết quả của cả hai bang khi trận kết thúc.
