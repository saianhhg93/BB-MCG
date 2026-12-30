# TASK `FIX_85`: đấu giá — ra giá, mua ngay và các lỗi đi kèm

**Trạng thái:** **ĐÃ DUYỆT** (28/12/2026). Người dùng duyệt cả D1–D10 theo đề xuất. Architect đã chốt A.2 và A.5 sau `RESULT_FIX85.md`; làm tiếp trọn bộ A → E.
**Người thực thi:** Gemini. **Architect / Reviewer:** Claude.
**Nền:** `b592708a`, làm trong `D:\MCG\MCG-Copy`, nhánh `sandbox/fix85`.
**Báo cáo:** `.handoff/RESULT_FIX85.md`.
**Có đổi DB:** thêm function trong schema `player`, 1 migration. Không thêm bảng hay cột.

> **Môi trường:** sandbox `mcgame-copy` chạy từ `D:\MCG\MCG-Copy`. Trước khi áp migration, kiểm `docker inspect supabase-db` phải trỏ tới `MCG-Copy`.

Đường dẫn rút gọn: `app/` = `internal/application/`, `h/` = `internal/presentation/rtmp/handlers/`.

## 0. Các điểm đã chốt

| # | Chốt | Lý do |
|---|---|---|
| **D1** | Ra giá là **trừ tiền ngay**. Bị vượt giá thì hoàn đủ qua thư | Không giữ tiền thì người thắng có thể đã tiêu hết lúc hết giờ |
| **D2** | Mỗi lần ra giá phải cao hơn giá hiện tại ít nhất **10 bạc** hoặc **1 vàng** | Đúng bước giá client điền sẵn (`AUCTION_BIDADD = [10, 1]`) |
| **D3** | Người đang dẫn đầu nâng giá thì chỉ trừ **phần chênh** | Không phải gửi thư hoàn tiền cho chính họ |
| **D4** | Món không có giá mua ngay thì **không mua ngay được** | Client đã có câu "Không thể mua ngay!". Code hiện tại lại bán theo giá khởi điểm |
| **D5** | Ra giá bằng hoặc cao hơn giá mua ngay thì server **từ chối và nhắc bấm mua ngay** | Client đã tự hỏi trước. Server không tự đổi ý định của người chơi |
| **D6** | Đã có người ra giá thì người bán **không hủy được** | Tránh người bán rút hàng khi giá chưa vừa ý |
| **D7** | Hết giờ: có người ra giá thì bán cho họ, hàng gửi qua thư. Không có thì trả người bán | Người thắng có thể đang offline |
| **D8** | Giữ phí sàn **5%**, trừ vào tiền người bán nhận | Đang như vậy |
| **D9** | Phí đăng bán tính **theo công thức client**: 0,1% (bạc) hoặc 0,2% (vàng) của giá trung bình, cộng 5 bạc mỗi giờ. Thời hạn 1–48 giờ | Server đang trừ khác số client hiện, xem mục 2 dòng 8 |
| **D10** | **Đổi vật phẩm lấy vật phẩm** (chỉ H5 có): chưa làm ở đợt này. Server từ chối đăng kiểu này, không trừ phí, không lấy đồ | Hiện đăng được, mất phí, nhưng không ai đổi được |

## 1. Quy định

- Mỗi phần A–E một commit cục bộ. **Không** `git push`, không amend, không stage `.handoff/`, không dùng worktree.
- **Không sửa** `.as`, SWF, bundle H5. Đợt này không cần. Không sửa `quietMethods`.
- Không `make game reset`. Không in mật khẩu DB. Không đụng dữ liệu nhân vật thật; test có DB phải tự tạo và tự dọn dữ liệu, hoặc chạy trong transaction rồi rollback.
- Không comment trong thân hàm Go. File dưới 400 dòng. `app/auction/service.go` đã 439 dòng nên phải tách: `create.go`, `bid.go`, `settle.go`. `h/npc/npc_click.go` đã 788 dòng, chỉ thêm lời gọi.
- SQL dài đặt trong function `player.*`. Làm đúng quy trình: viết file `.sql`, áp vào DB sandbox, thử, rồi `supabase db diff`. Không viết migration bằng tay.
- Test 🔴 phải đỏ trên nền cũ trước khi sửa. Test đỏ chỉ vì chưa có hàm thì ghi rõ như vậy.
- Thấy hiện trạng khác mục 2 thì dừng và ghi vào báo cáo.

## 2. Kết quả khảo sát

Đọc code, client và DB ở chế độ chỉ đọc. **Chưa chơi thử trong game.** Bảng `player.auctions` đang không có dòng nào.

| # | Hiện trạng | Bằng chứng |
|---|---|---|
| 1 | Client gọi `auctionBid` và `auctionBidMax`, server không đăng ký | `h/auction/handler.go`, `RegisterHandlers`; `AuctionPanel.as:2445,2644` |
| 2 | Danh sách "của tôi" luôn gửi rỗng. Mở lại bảng là không thấy hàng mình rao, nên không hủy được | `h/npc/npc_click.go:92` |
| 3 | Hủy xong server gọi `onCancelAuction`. Cả hai client chỉ có `onDelAuction` nên dòng không biến mất | `h/auction/handler.go:167`; `AuctionPanel.as:2041`; bundle H5 |
| 4 | Dòng hàng thiếu `lastTime` (số **giờ** còn lại), `pn` (người đang dẫn đầu), `type` (loại bảng để vẽ icon), `color` và `tid` (H5). Server gửi `endTime`, `colorCode`, client không đọc ở bảng này | `rowToDTO`; `AuctionPanel.as:1786,1977`; `RendererItemSlot.as`; H5 `drawListing`, `hoursLeft`, `rowLook` |
| 5 | **Trang bị có thể biến thành món khác.** 1628 trên 1891 mã trang bị trùng mã với một vật phẩm khác tên. Lúc giao hàng server tra vật phẩm trước nên tạo ra vật phẩm | `resolveItemType` ở `app/auction/helpers.go` và `app/mail/service.go:441` |
| 6 | Hàng trả qua thư mất màu: `colorCode` bị tách ra rồi bỏ | `CancelAuction`, `SweepExpired`, nhánh túi đầy của `Buyout` |
| 7 | Hàm `Buyout` có sẵn, nhưng không có giá mua ngay thì bán theo **giá khởi điểm**. Khi có ra giá, ai cũng có thể lấy món đó với giá thấp hơn giá đang đấu | `app/auction/service.go`, `Buyout` |
| 8 | Phí đăng: client hiện `giá TB × 0,1 / 100 + giờ × 5`; server trừ `giá TB / 100 + giờ × 10` (vàng: `giá TB × 5`). Client cho tối đa 48 giờ, server cho 72 | `computeListingFee`; `AuctionPanel.as:1952`; `GamePredef.as:959-962` |
| 9 | Người bán có thể rao vàng thì phí vẫn trả bằng bạc. Đây là đúng ý client | như dòng 8 |
| 10 | `auctionExchange` là RPC đổi vật phẩm của H5, nhưng server lại chạy `Buyout` và trừ tiền | `h/auction/handler.go`, `AuctionExchange` |
| 11 | Hết giờ hoặc hủy đều không xét người ra giá, vì trước nay chưa có | `SweepExpired`, `CancelAuction` |
| 12 | Trả tiền lại khi lỗi bằng cách ghi đè cả bản chụp nhân vật cũ (`origBuyer`), có thể xoá mất thay đổi khác vừa xảy ra | `Buyout`, `CreateAuction` |
| 13 | Thư gửi **sau** khi đã chốt giao dịch. Gửi thư lỗi hai lần thì chỉ ghi log, đồ hoặc tiền mất | `Buyout`, `SweepExpired`, `CancelAuction` |
| 14 | Có sẵn bảng `player.auction_bids` và các cột `current_bid`, `bidder_id`, `bid_count`. Lúc tạo, `current_bid` = giá khởi điểm | DB |
| 15 | Hai RPC này được gọi kiểu chờ trả lời, nên **không** thêm vào danh sách notify. Giới hạn tần suất đang đặt nhầm tên (`bidAuction`, `buyAuction`, `sellAuction`) | `ws_notify_rpcs.go`; `dispatcher.go:211-213` |
| 16a | Cấp sao, cường hoá, độ bền mất khi qua đấu giá; thư cũng không mang theo. Giao dịch trực tiếp thì giữ đủ | `CreateAuction`; `mail.Attachment`; so với `cloneItemForTrade` ở `app/trade/service.go:915` |
| 16 | Pet không rao được: client gửi `slotId = -1` và `petId`, server từ chối | `CreateAuction` |

### Hợp đồng với client

| RPC | Tham số | Trả về khi được | Trả về khi từ chối |
|---|---|---|---|
| `auctionBid` | `id`, `giá` | `{flag: true, info, auctionData: <dòng hàng mới>}` | `{flag: false, info}` |
| `auctionBidMax` | `id` | `{flag: true, info, auctionId}` | `{flag: false, info}` |

- Luôn trả object. Flash đọc `_arg_1.flag` mà không kiểm null, trả `nil` là lỗi script.
- `info` là câu tiếng Việt cho người chơi, cả khi được lẫn khi từ chối. Không trả chuỗi lỗi tiếng Anh của Go.
- `auctionData` phải cùng hàm dựng dòng với `auctionSearch`.

## A. DTO, danh sách của tôi, hủy

1. `rowToDTO` thêm `lastTime` (giờ, làm tròn lên, không âm), `pn` (tên người dẫn đầu, rỗng nếu chưa có), `type`, `tid`, `color`. Giữ các khoá đang có.
2. **Đã chốt:** `type` = 18 (trang bị) hoặc 28 (vật phẩm), `tid` = mã mẫu, `itemId` = mã tổng hợp của dòng đấu giá. Làm theo mục **A2** bên dưới. Không dùng 19/29: H5 cộng 1 vào `type` để tìm bảng mẫu nên không vẽ được.
3. Lấy tên người dẫn đầu cùng lượt với tên người bán, không truy vấn từng dòng.
4. `onInitViewAuctionP` gửi `myAuctionList` thật, dạng object theo mã như `list` của `auctionSearch`. Lấy riêng theo người bán, không lọc từ 250 dòng chung. NPC handler nhận qua interface nhỏ.
5. Hủy thành công thì gọi `onDelAuction(id)`. Bị từ chối (D6) thì gọi **`onSystemMidMsgOrNote(câu tiếng Việt)`**, không dùng `onSystemMidMsg`. Đã đọc bytecode SWF: lớp nhận thật là `CallBack` (bản `.as` giải mã dở), hàm này gọi cả `sysMidNote` lẫn `sysMidMsg`, còn `onSystemMidMsg` chỉ gọi `sysMidMsg`. H5 cũng hiện cả hai kiểu. Thân rỗng trong `CallBackGlobal.as` thuộc kết nối khác, không liên quan.

### A2. Mã tổng hợp và `gdc`

1. Một hằng `1_000_000_000` và hai hàm đổi qua lại, đặt ở `internal/domain/auction`, dùng chung cho DTO và `gdc`. Dải hợp lệ: lớn hơn 1.000.000.000 và không quá 2.147.483.647. Mã đấu giá vượt dải thì từ chối đăng.
2. Dải này không trùng túi đồ (`character_items` mới tới 372) và mã đấu giá không dùng lại. `dungeonrun` cũng dùng mốc 1 tỉ nhưng cho NPC, không đi qua `gdc(18/28)`.
3. Nhánh đấu giá phải đứng **đầu tiên** trong `getSingleDataConfig` và `GetDataPackageClient`. Mã nằm trong dải thì trả kết quả luôn, **không rơi xuống** kho bang, túi đồ, DB hay bước tìm theo mã mẫu. Không còn hàng, sai loại 18/28 hoặc lỗi đọc: `gdc` trả `data: nil`, không trả lỗi.
4. Đọc một dòng theo khoá chính, chỉ khi `status = 0`. Dòng hết hạn chưa quét vẫn trả, vì còn nằm trong danh sách của người bán. Handler nhận qua interface nhỏ.
5. Dựng `domainitem.Item` đầy đủ từ dòng đấu giá rồi gọi `BuildClientItemDTO`, sau đó đi qua bước làm giàu dữ liệu như món trong túi. Không ghép DTO bằng tay.
6. **Không để lộ** metadata nội bộ, `wants`, người bán hay người ra giá trong DTO này, vì ai cũng gọi được.
7. `color` ở dòng hàng và ở `gdc` phải giống nhau. Trang bị dùng bậc màu hiển thị (`EquipmentDisplayColorFromColorCode`), không gửi thẳng `colorCode`.
8. **Ô rao trên H5:** sau khi đăng, H5 chỉ xoá món khỏi ô rao nếu `onAddAuction.itemId` bằng mã món gốc. Vì vậy gửi `onAddAuction` **hai lần**: lần đầu `itemId` = mã món gốc, lần sau = mã tổng hợp. Cả hai client đều ghi đè theo `id` nên không bị nhân đôi dòng.

🔴 Test: đủ khoá trong DTO; mở lại bảng thấy hàng của mình; hủy gọi đúng `onDelAuction`; hủy bị từ chối gọi `onSystemMidMsgOrNote`; `gdc` trả đúng thuộc tính, màu, cấp sao và không lộ metadata; hàng đã bán, sai loại, ngoài dải đều ra `nil`; mã tổng hợp không bao giờ trả nhầm món trong túi; `onAddAuction` gửi đúng thứ tự hai mã.

## B. Giữ đúng loại và màu của món

1. Lúc rao, lưu vào metadata trong `item_properties`: loại thật (`it.ItemType`), màu, **cấp sao (`StarLevel`), cường hoá (`EnchantLevel`), độ bền và độ bền tối đa**. Bốn giá trị sau nằm ở cột riêng, không nằm trong `Properties`, nên hiện đang mất khi rao, bán, hủy hay hết giờ. Tên khoá không được trùng thuộc tính thật.
2. Giao hàng, trả hàng đều dùng metadata này, không tra lại theo mã. `enrichRow` cũng dùng nó để lấy đúng tên, loại, cấp.
3. Thư hệ thống mang metadata theo. `TakeMail` đọc, bỏ khỏi thuộc tính rồi mới tạo món đúng loại, đúng màu, đúng cấp sao, cường hoá và độ bền. `mailToDTO` ưu tiên metadata, không có thì giữ cách cũ.
4. Thư người chơi gửi nhau (`SendMail`) có cùng lỗi loại: gắn metadata tương tự.
5. Thư cũ không có metadata: giữ nguyên cách xử lý hiện tại.

🔴 Test, dùng một cặp mã trùng có thật trong `data`: trang bị có dòng thuộc tính và màu, đi qua từng đường (bán, hủy, hết giờ, túi đầy, thư người chơi), nhận lại phải đúng loại, màu, thuộc tính, cấp sao, cường hoá, độ bền. Hạn dùng của món có thời hạn không được tính lại từ đầu. Món xếp chồng khi gộp vào chồng có sẵn không được đè thuộc tính của chồng đó. Metadata không lọt vào thuộc tính của món.

## C. Ra giá và mua ngay

**SQL.** Mỗi việc dưới đây là một lời gọi function, để hàng, giá và thư cùng thành công hoặc cùng không:

| Function | Việc |
|---|---|
| `player.place_auction_bid` | Khoá dòng, kiểm lại giá và người dẫn đầu, ghi `current_bid`, `bidder_id`, `bid_count`, thêm `auction_bids`, tạo thư hoàn tiền cho người bị vượt |
| `player.settle_auction` | Đổi trạng thái và tạo mọi thư đi kèm: hàng cho người mua hoặc người bán, tiền cho người bán, hoàn tiền cho người đang dẫn đầu |

Dùng lại `player.insert_mail` và `player.insert_mail_attachment` bên trong. `mails.gold` là `integer`: giá vàng vượt mức này phải bị từ chối từ lúc rao và lúc ra giá, không ép kiểu.

**Luồng ở Go:**

1. `defer itemService.LockCharacter(buyerID)()` **trước**, rồi mới khoá dòng đấu giá. Không bao giờ khoá nhân vật thứ hai: người bán và người bị vượt giá nhận qua thư.
2. Đọc nhân vật, kiểm, trừ tiền không khoá (`Money` hoặc `Gold`), lưu nhân vật **xuống DB ngay** (`PlayerCache.SavePlayer`, `cache/player_cache.go:279`), sau đó mới gọi function. Ghi nhân vật thường chỉ vào cache. Nếu server sập sau khi ghi giá mà chưa ghi tiền thì người đó được ra giá miễn phí.
3. Function báo từ chối thì đọc lại nhân vật và **cộng trả đúng số vừa trừ**. Không ghi đè bản chụp cũ. Sửa luôn chỗ này trong `CreateAuction`.
4. Không rõ đã ghi hay chưa (mất kết nối lúc commit) thì đọc lại dòng đấu giá để biết, trước khi cộng trả.
5. Thành công thì gửi `onUPP` cho người mua.

**Từ chối khi:** hết hạn hoặc đã bán; hàng của chính mình; thiếu tiền; giá thấp hơn mức D2; giá từ mức mua ngay trở lên (D5); không có giá mua ngay (D4, chỉ `auctionBidMax`); số lẻ, `NaN`, vô cực, âm hoặc quá lớn.

**Mua ngay:** hàng vào túi như hiện nay, túi đầy thì qua thư. Đang có người khác dẫn đầu thì hoàn tiền cho họ. Chính người dẫn đầu mua ngay thì chỉ trả phần còn thiếu.
Vì hàng có thể vào túi hoặc thư, phải quyết trước khi chốt: còn ô trống thì function không tạo thư hàng, và nếu thêm vào túi lỗi thì gửi thư ngay. Ghi rõ trong báo cáo cách làm và chỗ còn rủi ro.

**`auctionExchange`:** không gọi `Buyout` nữa. Trả `{flag: false, code: "not_exchange", info}`, không trừ gì.

**Đăng bán:** từ chối loại 3 (D10); phí và thời hạn theo D9, làm tròn giống client.

**Giới hạn tần suất:** thêm `auctionBid`, `auctionBidMax` 1000 ms, bỏ ba tên sai nếu đúng là không RPC nào dùng.

🔴 Test:
- Hai RPC trả đúng hợp đồng, cả khi được và khi từ chối.
- A ra giá, B vượt: A nhận thư đúng số, B bị trừ đúng số. A nâng giá của chính mình: chỉ trừ phần chênh, không có thư.
- 8 người ra giá cùng lúc trên DB thật: tổng tiền bị trừ trừ đi tổng hoàn đúng bằng `current_bid`.
- Ra giá và mua ngay cùng lúc, mua ngay và hết giờ cùng lúc: chỉ một bên thắng, không ai mất tiền hay mất hàng.
- Đang có giá 900, giá khởi điểm 100, không có giá mua ngay: không ai lấy được với 100.
- Function lỗi: tiền về đúng, thay đổi khác của nhân vật không bị xoá.

## D. Hủy và hết giờ

1. Hủy khi đã có người ra giá: từ chối (D6).
2. Hết giờ, có người ra giá: `StatusSold`, hàng cho người thắng, tiền trừ 5% cho người bán. Không có: `StatusExpired`, trả hàng.
3. Thư đi cùng giao dịch, không gửi sau. Một món lỗi thì ghi log, xử lý tiếp món khác, lượt quét sau thử lại.
4. Lượt quét giữ 5 phút một lần, chạy thêm một lần lúc server khởi động.

🔴 Test: đủ ba nhánh; chạy quét hai lần không giao hai lần; thư lỗi thì món vẫn ở trạng thái đang rao.

## E. Tài liệu và dọn

- Cập nhật `docs/memory/economy-mail-auction-bank.md`, thêm một dòng vào `docs/CHANGELOG_FIXES.md`.
- Log các từ chối ở mức `Info` với mã nhân vật và mã đấu giá.

## 3. Không làm trong đợt này

- Rao bán pet (dòng 16) và đổi vật phẩm lấy vật phẩm (D10). Hai việc này nên gộp thành một FIX riêng.
- Tìm kiếm chỉ xét 250 món mới nhất rồi mới lọc. Chưa ảnh hưởng khi server còn ít người.
- Nhiều chỗ khác (shop, giao dịch) chưa dùng `LockCharacter`, nên vẫn có khe hở nhỏ khi hai thao tác tiền chạy cùng lúc. Có từ trước, không sửa ở đây.

## 4. Kiểm trước khi nộp

- `GOARCH=amd64 go test ./...`, `make vet`, `make build`. Dán kết quả thật. Test bị bỏ qua thì ghi rõ vì sao.
- Test có DB phải **chạy thật**, không được skip.
- `supabase db diff` sau migration ra rỗng. Migration không có `insert` dữ liệu.
- `git diff --name-only b592708a` không có file `.as`, SWF, bundle H5.

## 5. Người dùng chơi thử sau khi PASS

Cần 3 nhân vật, thử cả Flash và H5. Quản Lý Đấu Giá là NPC 283, 507, 524.

- [ ] A rao một trang bị có màu và dòng cộng thêm. Phí bị trừ đúng số bảng hiện.
- [ ] A đóng rồi mở lại bảng: vẫn thấy món ở tab của mình, đúng icon và số giờ còn lại.
- [ ] B ra giá, C vượt giá. B nhận lại đủ tiền qua thư. Bảng hiện tên C.
- [ ] A thử hủy: bị từ chối, có thông báo.
- [ ] B mua ngay. C nhận lại tiền, A nhận tiền trừ 5%, B có đúng món, đúng màu, đúng dòng.
- [ ] A rao món khác rồi hủy khi chưa ai ra giá: dòng biến mất ngay, món về thư còn nguyên.
- [ ] Rao 1 giờ, có người ra giá, chờ hết giờ: người thắng nhận hàng qua thư.
