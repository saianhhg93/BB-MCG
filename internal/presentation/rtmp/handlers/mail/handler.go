// RTMP RPC handlers for in-game mail (showMailP, addMail, getMail, checkMailReceiver, closeMail, delMail, delMails, setReadDate, takeMail).
package mail

import (
	"strconv"
	"time"

	appitem "mcgame-server/internal/application/item"
	appmail "mcgame-server/internal/application/mail"
	domainauth "mcgame-server/internal/domain/auth"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainmail "mcgame-server/internal/domain/mail"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

type Handler struct {
	service     *appmail.Service
	itemService *appitem.Service
	accountRepo domainauth.AccountRepository
	rtmpServer  *rtmp.Server
	gameData    *gamedata.Manager
	logger      *zap.Logger
}

func NewHandler(service *appmail.Service, logger *zap.Logger) *Handler {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Handler{
		service: service,
		logger:  logger,
	}
}

func (h *Handler) SetAccountRepository(repo domainauth.AccountRepository) {
	h.accountRepo = repo
}

func (h *Handler) SetRTMPServer(srv *rtmp.Server) {
	h.rtmpServer = srv
}

func (h *Handler) SetGameDataManager(gd *gamedata.Manager) {
	h.gameData = gd
}

func (h *Handler) SetItemService(svc *appitem.Service) {
	h.itemService = svc
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("showMailP", h.ShowMailP)
	dispatcher.Register("addMail", h.AddMail)
	dispatcher.Register("getMail", h.GetMail)
	dispatcher.Register("checkMailReceiver", h.CheckMailReceiver)
	dispatcher.Register("closeMail", h.CloseMail)
	dispatcher.Register("delMail", h.DelMail)
	dispatcher.Register("delMails", h.DelMails)
	dispatcher.Register("setReadDate", h.SetReadDate)
	dispatcher.Register("takeMail", h.TakeMail)
}

func (h *Handler) ShowMailP(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := parseCharID(ctx)
	if !ok {
		return nil, nil
	}
	mails, err := h.service.ListMails(ctx.Context, charID)
	if err != nil {
		h.logger.Error("showMailP failed", zap.Int64("char_id", charID), zap.Error(err))
		return map[string]interface{}{
			"mailList":    map[string]interface{}{},
			"currentTime": float64(time.Now().UnixMilli()),
		}, nil
	}
	mailMap := make(map[string]interface{}, len(mails))
	for _, m := range mails {
		mailMap[strconv.FormatInt(m.ID, 10)] = h.mailToDTO(m)
	}
	return map[string]interface{}{
		"mailList":    mailMap,
		"currentTime": float64(time.Now().UnixMilli()),
	}, nil
}

func (h *Handler) GetMail(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := parseCharID(ctx)
	if !ok || len(args) < 1 {
		return nil, nil
	}
	mailID, okID := parseInt64Arg(args[0])
	if !okID {
		return nil, nil
	}
	m, err := h.service.GetMail(ctx.Context, charID, mailID)
	if err != nil || m == nil {
		return nil, nil
	}
	return h.mailToDTO(m), nil
}

func (h *Handler) CheckMailReceiver(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := parseCharID(ctx)
	if !ok || len(args) < 1 {
		return map[string]interface{}{"index": appmail.ReceiverErrNotFound, "name": ""}, nil
	}
	name, _ := args[0].(string)
	idx, resolved, err := h.service.CheckReceiver(ctx.Context, charID, name)
	if err != nil {
		return map[string]interface{}{"index": appmail.ReceiverErrNotFound, "name": name}, nil
	}
	return map[string]interface{}{
		"index": idx,
		"name":  resolved,
	}, nil
}

func (h *Handler) AddMail(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := parseCharID(ctx)
	if !ok || len(args) < 2 {
		return false, nil
	}
	recipientName, _ := args[0].(string)
	payload, okMap := args[1].(map[string]interface{})
	if !okMap {
		return false, nil
	}
	if len(args) >= 3 && h.accountRepo != nil {
		if passHash, okStr := args[2].(string); okStr && passHash != "" {
			if err := rtmputils.VerifySecondaryPassword(ctx.Context, h.accountRepo, ctx.AccountID, passHash); err != nil {
				if ctx != nil && ctx.Connection != nil {
					_ = rtmputils.NotifySecondaryPasswordFailure(ctx.Connection)
				}
				return false, nil
			}
			if ctx != nil && ctx.Connection != nil {
				_ = rtmputils.CacheSecondaryPassword(ctx.Connection, passHash)
			}
		}
	}

	req := appmail.SendRequest{
		RecipientName: recipientName,
		Title:         stringArg(payload["subject"]),
		Content:       stringArg(payload["text"]),
		Money:         int64Arg(payload["money"]),
		Gold:          int(int64Arg(payload["gold"])),
		CODFlag:       int(int64Arg(payload["codFlag"])),
		CODMoney:      int64Arg(payload["codMoney"]),
		CODGold:       int(int64Arg(payload["codGold"])),
		AttachItemID:  int64Arg(payload["id"]),
		AttachType:    int(int64Arg(payload["type"])),
	}

	res, err := h.service.SendMail(ctx.Context, charID, req)
	if err != nil {
		rtmputils.NoticeGuarded(ctx.Connection, err)
		h.logger.Warn("addMail failed", zap.Int64("sender_id", charID), zap.Error(err))
		return false, nil
	}

	if ctx != nil && ctx.Connection != nil {
		if res.RemovedSID > 0 && req.AttachItemID > 0 {
			_ = ctx.Connection.SendCallback("onDelCharactorSlot", float64(req.AttachItemID), res.RemovedSID)
		}
		if res.Sender != nil && (req.Money > 0 || req.Gold > 0) {
			_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
				"money": res.Sender.Money,
				"gold":  res.Sender.Gold,
			})
		}
	}

	h.PushNewMail(res.Mail)
	return true, nil
}

func (h *Handler) PushNewMail(mail *domainmail.Mail) {
	if h.rtmpServer == nil || mail == nil {
		return
	}
	if conn := h.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(mail.RecipientID, 10)); conn != nil {
		_ = conn.SendCallback("onAddMail", h.mailToDTO(mail))
	}
}

func (h *Handler) CloseMail(_ *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return nil, nil
}

func (h *Handler) DelMail(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := parseCharID(ctx)
	if !ok || len(args) < 1 {
		return float64(0), nil
	}
	mailID, okID := parseInt64Arg(args[0])
	if !okID {
		return float64(0), nil
	}
	delID, err := h.service.DeleteMail(ctx.Context, charID, mailID)
	if err != nil {
		h.logger.Warn("delMail failed", zap.Int64("char_id", charID), zap.Int64("mail_id", mailID), zap.Error(err))
		return float64(0), nil
	}
	return float64(delID), nil
}

func (h *Handler) DelMails(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := parseCharID(ctx)
	if !ok || len(args) < 1 {
		return []interface{}{}, nil
	}
	rawIDs, okSlice := args[0].([]interface{})
	if !okSlice {
		return []interface{}{}, nil
	}
	ids := make([]int64, 0, len(rawIDs))
	for _, r := range rawIDs {
		if id, okID := parseInt64Arg(r); okID && id > 0 {
			ids = append(ids, id)
		}
	}
	deleted, err := h.service.DeleteMails(ctx.Context, charID, ids)
	if err != nil {
		return []interface{}{}, nil
	}
	out := make([]interface{}, 0, len(deleted))
	for _, id := range deleted {
		out = append(out, float64(id))
	}
	return out, nil
}

func (h *Handler) SetReadDate(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := parseCharID(ctx)
	if !ok || len(args) < 1 {
		return nil, nil
	}
	mailID, okID := parseInt64Arg(args[0])
	if !okID {
		return nil, nil
	}
	readMs, err := h.service.MarkRead(ctx.Context, charID, mailID)
	if err != nil {
		return nil, nil
	}
	return map[string]interface{}{
		"id":      float64(mailID),
		"newDate": float64(readMs),
	}, nil
}

func (h *Handler) TakeMail(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := parseCharID(ctx)
	if !ok || len(args) < 1 {
		return float64(0), nil
	}
	mailID, okID := parseInt64Arg(args[0])
	if !okID {
		return float64(0), nil
	}
	if len(args) >= 2 && h.accountRepo != nil {
		if passHash, okStr := args[1].(string); okStr && passHash != "" {
			if err := rtmputils.VerifySecondaryPassword(ctx.Context, h.accountRepo, ctx.AccountID, passHash); err != nil {
				if ctx != nil && ctx.Connection != nil {
					_ = rtmputils.NotifySecondaryPasswordFailure(ctx.Connection)
				}
				return float64(0), nil
			}
		}
	}

	res, err := h.service.TakeMail(ctx.Context, charID, mailID)
	if err != nil {
		h.logger.Warn("takeMail failed", zap.Int64("char_id", charID), zap.Int64("mail_id", mailID), zap.Error(err))
		return float64(0), nil
	}

	if ctx != nil && ctx.Connection != nil {
		if res.Recipient != nil {
			_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
				"money": res.Recipient.Money,
				"gold":  res.Recipient.Gold,
			})
		}
		for _, it := range res.GrantedItems {
			dto := it.ToDTO()
			if h.itemService != nil {
				dto = h.itemService.BuildClientItemDTO(it)
			}
			if it.ItemType == domainitem.ItemTypeEquipment {
				_ = ctx.Connection.SendCallback("onCreateEquiptInst", dto)
			} else {
				_ = ctx.Connection.SendCallback("onCreateItemInstance", dto)
			}
			_ = ctx.Connection.SendCallback("onAddCharactorSlot", dto)
		}
	}
	return float64(res.MailID), nil
}

func (h *Handler) mailToDTO(m *domainmail.Mail) map[string]interface{} {
	readDate := float64(-1)
	if m.ReadAt != nil {
		readDate = float64(m.ReadAt.UnixMilli())
	}
	codFlag := -1
	var codMoney int64
	var codGold int
	if m.CODPrice > 0 {
		codFlag = 1
		if m.CODCurrency == domainchar.BasicCurrencyGold {
			codGold = int(m.CODPrice)
		} else {
			codMoney = m.CODPrice
		}
	}
	itemType := -1
	itemID := -1
	stackNum := -1
	if len(m.Attachments) > 0 && !m.AttachmentsClaimed {
		att := m.Attachments[0]
		_, meta := domainitem.ExtractTransferMeta(att.Properties)
		if meta.HasItemType {
			if meta.ItemType == domainitem.ItemTypeEquipment {
				itemType = 18
			} else {
				itemType = 28
			}
		} else {
			itemType = 28
			if h.gameData != nil && h.gameData.GetEquipment(att.TemplateID) != nil {
				itemType = 18
			}
		}
		itemID = att.TemplateID
		stackNum = att.StackCount
	}
	return map[string]interface{}{
		"id":       float64(m.ID),
		"senderId": float64(m.SenderID),
		"sn":       m.SenderName,
		"subject":  m.Title,
		"text":     m.Content,
		"date":     float64(m.CreatedAt.UnixMilli()),
		"readDate": readDate,
		"money":    float64(m.Money),
		"gold":     float64(m.Gold),
		"codFlag":  codFlag,
		"codMoney": float64(codMoney),
		"codGold":  float64(codGold),
		"itemType": itemType,
		"itemId":   itemID,
		"stackNum": stackNum,
	}
}

func parseCharID(ctx *rtmp.RPCContext) (int64, bool) {
	if ctx == nil || ctx.CharacterID == "" {
		return 0, false
	}
	id, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return 0, false
	}
	return id, true
}

func parseInt64Arg(v interface{}) (int64, bool) {
	switch x := v.(type) {
	case float64:
		return int64(x), true
	case int:
		return int64(x), true
	case int64:
		return x, true
	case string:
		n, err := strconv.ParseInt(x, 10, 64)
		return n, err == nil
	}
	return 0, false
}

func int64Arg(v interface{}) int64 {
	n, _ := parseInt64Arg(v)
	return n
}

func stringArg(v interface{}) string {
	s, _ := v.(string)
	return s
}
