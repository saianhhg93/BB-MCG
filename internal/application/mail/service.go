// Application service for player and system mail, attachments, COD settlement, and atomic claims.
package mail

import (
	"context"
	"errors"
	"strings"
	"time"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainmail "mcgame-server/internal/domain/mail"
	"mcgame-server/internal/gamedata"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	ReceiverErrNotFound  = 4
	ReceiverErrSelf      = 2
	ReceiverErrInboxFull = 13
	ReceiverValid        = 24
)

type SendRequest struct {
	RecipientName string
	Title         string
	Content       string
	Money         int64
	Gold          int
	CODFlag       int
	CODMoney      int64
	CODGold       int
	AttachItemID  int64
	AttachType    int
}

type SendResult struct {
	Mail       *domainmail.Mail
	RemovedSID int
	Sender     *domainchar.Character
}

type TakeResult struct {
	MailID       int64
	Recipient    *domainchar.Character
	GrantedItems []*domainitem.Item
}

type Service struct {
	mailRepo    domainmail.Repository
	charRepo    domainchar.Repository
	itemService *appitem.Service
	gameData    *gamedata.Manager
	logger      *zap.Logger
}

func NewService(
	mailRepo domainmail.Repository,
	charRepo domainchar.Repository,
	itemService *appitem.Service,
	gameData *gamedata.Manager,
	logger *zap.Logger,
) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{
		mailRepo:    mailRepo,
		charRepo:    charRepo,
		itemService: itemService,
		gameData:    gameData,
		logger:      logger,
	}
}

func (s *Service) ListMails(ctx context.Context, charID int64) ([]*domainmail.Mail, error) {
	return s.mailRepo.ListByRecipient(ctx, charID)
}

func (s *Service) GetMail(ctx context.Context, charID, mailID int64) (*domainmail.Mail, error) {
	return s.mailRepo.GetByID(ctx, mailID, charID)
}

func (s *Service) CheckReceiver(ctx context.Context, senderID int64, recipientName string) (int, string, error) {
	trimmed := strings.TrimSpace(recipientName)
	if trimmed == "" {
		return ReceiverErrNotFound, recipientName, nil
	}
	target, err := s.charRepo.FindByName(ctx, trimmed)
	if err != nil || target == nil {
		return ReceiverErrNotFound, trimmed, nil
	}
	if target.ID == senderID {
		return ReceiverErrSelf, target.Name, nil
	}
	count, err := s.mailRepo.CountByRecipient(ctx, target.ID)
	if err != nil {
		return ReceiverErrNotFound, target.Name, err
	}
	if count >= domainmail.MaxInboxCount {
		return ReceiverErrInboxFull, target.Name, nil
	}
	return ReceiverValid, target.Name, nil
}

func (s *Service) SendMail(ctx context.Context, senderID int64, req SendRequest) (*SendResult, error) {
	if req.Money < 0 || req.Gold < 0 || req.CODMoney < 0 || req.CODGold < 0 {
		return nil, errors.New("invalid mail currency amount")
	}
	sender, err := s.charRepo.FindByID(ctx, senderID)
	if err != nil || sender == nil {
		return nil, errors.New("sender not found")
	}
	trimmed := strings.TrimSpace(req.RecipientName)
	recipient, err := s.charRepo.FindByName(ctx, trimmed)
	if err != nil || recipient == nil {
		return nil, errors.New("recipient not found")
	}
	if recipient.ID == sender.ID {
		return nil, errors.New("cannot mail self")
	}
	count, err := s.mailRepo.CountByRecipient(ctx, recipient.ID)
	if err != nil {
		return nil, err
	}
	if count >= domainmail.MaxInboxCount {
		return nil, errors.New("recipient inbox full")
	}

	var removedSID int
	var attachments []domainmail.Attachment
	var attachedItem *domainitem.Item
	if req.AttachItemID > 0 && s.itemService != nil {
		it, err := s.itemService.GetItemByID(ctx, senderID, req.AttachItemID)
		if err != nil || it == nil {
			return nil, errors.New("attached item not found")
		}
		if it.IsBound || it.SlotType == domainitem.SlotTypeEquipped {
			return nil, errors.New("cannot attach bound or equipped item")
		}
		if it.Guarded() {
			return nil, pkgerrors.ErrItemGuarded
		}
		attachedItem = it
		removedSID = it.CalculateSID()
		packedProps := domainitem.PackTransferProperties(it, nil)
		if _, hasT := packedProps["t"]; !hasT && it.ItemType != domainitem.ItemTypeEquipment && s.gameData != nil {
			if ms := appitem.ResolveItemExpiryMs(it, s.gameData.GetItem(it.TemplateID)); ms > 0 {
				packedProps["t"] = ms
			}
		}
		attachments = append(attachments, domainmail.Attachment{
			SlotIndex:  0,
			TemplateID: it.TemplateID,
			StackCount: it.StackCount,
			IsBound:    it.IsBound,
			Properties: packedProps,
		})
	}

	origSender := sender.Clone()
	if req.Money > 0 {
		if _, err := sender.DeductBasicCurrency(domainchar.BasicCurrencyMoney, req.Money); err != nil {
			return nil, err
		}
	}
	if req.Gold > 0 {
		if _, err := sender.DeductBasicCurrency(domainchar.BasicCurrencyGold, int64(req.Gold)); err != nil {
			return nil, err
		}
	}

	if attachedItem != nil {
		if _, err := s.itemService.DropItem(ctx, senderID, attachedItem.ID); err != nil {
			return nil, err
		}
	}

	restoreAttachment := func() {
		if attachedItem == nil {
			return
		}
		if restoreErr := s.itemService.RestoreItemAtSlot(ctx, senderID, attachedItem); restoreErr == nil {
			return
		} else {
			s.logger.Warn("SendMail RestoreItemAtSlot failed; falling back to system mail",
				zap.Int64("char_id", senderID),
				zap.Int64("orig_item_id", attachedItem.ID),
				zap.Int("template_id", attachedItem.TemplateID),
				zap.Error(restoreErr))
		}
		if _, mailErr := s.SendSystemMail(ctx, senderID, "Hoàn trả vật phẩm gửi thư", "Không thể trả trực tiếp vào túi đồ, vật phẩm đã được gửi lại qua thư.", 0, 0, attachments); mailErr == nil {
			return
		} else if _, retryErr := s.SendSystemMail(ctx, senderID, "Hoàn trả vật phẩm gửi thư", "Không thể trả trực tiếp vào túi đồ, vật phẩm đã được gửi lại qua thư.", 0, 0, attachments); retryErr != nil {
			s.logger.Error("Failed to restore or fallback-mail attachment after SendMail failure",
				zap.Int64("char_id", senderID),
				zap.Int64("orig_item_id", attachedItem.ID),
				zap.Int("template_id", attachedItem.TemplateID),
				zap.Int("stack_count", attachedItem.StackCount),
				zap.Int("color_code", attachedItem.ColorCode),
				zap.Int("star_level", attachedItem.StarLevel),
				zap.Int("enchant_level", attachedItem.EnchantLevel),
				zap.Error(retryErr))
		}
	}

	if req.Money > 0 || req.Gold > 0 {
		if err := s.charRepo.Update(ctx, sender); err != nil {
			restoreAttachment()
			return nil, err
		}
	}

	var codPrice int64
	var codCurrency int
	if req.CODFlag == 1 && len(attachments) > 0 {
		if req.CODGold > 0 {
			codPrice = int64(req.CODGold)
			codCurrency = domainchar.BasicCurrencyGold
		} else if req.CODMoney > 0 {
			codPrice = req.CODMoney
			codCurrency = domainchar.BasicCurrencyMoney
		}
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = "Thư mới"
	}
	exp := time.Now().Add(time.Duration(domainmail.DefaultUnreadDays) * 24 * time.Hour)
	m := &domainmail.Mail{
		SenderID:       sender.ID,
		SenderName:     sender.Name,
		RecipientID:    recipient.ID,
		MailType:       domainmail.MailTypePlayer,
		Title:          title,
		Content:        req.Content,
		Money:          req.Money,
		Gold:           req.Gold,
		CODPrice:       codPrice,
		CODCurrency:    codCurrency,
		HasAttachments: len(attachments) > 0,
		ExpiresAt:      &exp,
		Attachments:    attachments,
	}
	if _, err := s.mailRepo.Create(ctx, m); err != nil {
		restoreAttachment()
		if req.Money > 0 || req.Gold > 0 {
			_ = s.charRepo.Update(ctx, origSender)
		}
		return nil, err
	}
	return &SendResult{Mail: m, RemovedSID: removedSID, Sender: sender}, nil
}

func (s *Service) SendSystemMail(
	ctx context.Context,
	recipientID int64,
	title string,
	content string,
	money int64,
	gold int,
	attachments []domainmail.Attachment,
) (*domainmail.Mail, error) {
	exp := time.Now().Add(time.Duration(domainmail.DefaultUnreadDays) * 24 * time.Hour)
	m := &domainmail.Mail{
		SenderID:       0,
		SenderName:     "Hệ Thống",
		RecipientID:    recipientID,
		MailType:       domainmail.MailTypeSystem,
		Title:          title,
		Content:        content,
		Money:          money,
		Gold:           gold,
		HasAttachments: len(attachments) > 0,
		ExpiresAt:      &exp,
		Attachments:    attachments,
	}
	if _, err := s.mailRepo.Create(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *Service) MarkRead(ctx context.Context, charID, mailID int64) (int64, error) {
	readAt, err := s.mailRepo.MarkRead(ctx, mailID, charID)
	if err != nil {
		return 0, err
	}
	return readAt.UnixMilli(), nil
}

func (s *Service) TakeMail(ctx context.Context, charID, mailID int64) (*TakeResult, error) {
	var result TakeResult
	result.MailID = mailID

	var beforeBag map[int64]int
	var origRecipient *domainchar.Character
	var recipientUpdated bool

	rollbackClaim := func() {
		if s.itemService != nil && beforeBag != nil {
			if afterItems, listErr := s.itemService.GetAllItems(ctx, charID); listErr == nil {
				for _, it := range afterItems {
					if it.SlotType != domainitem.SlotTypeBag {
						continue
					}
					delta := it.StackCount - beforeBag[it.ID]
					if delta > 0 {
						_, _, _ = s.itemService.ConsumeItemStackByID(ctx, charID, it.ID, delta)
					}
				}
			}
		}
		beforeBag = nil
		result.GrantedItems = nil
		if recipientUpdated && origRecipient != nil {
			_ = s.charRepo.Update(ctx, origRecipient)
			recipientUpdated = false
		}
	}

	locked, err := s.mailRepo.ClaimWithLock(ctx, mailID, charID, func(m *domainmail.Mail) error {
		recipient, err := s.charRepo.FindByID(ctx, charID)
		if err != nil || recipient == nil {
			return errors.New("recipient not found")
		}
		origRecipient = recipient.Clone()

		if s.itemService != nil && len(m.Attachments) > 0 {
			remainingSlots, slotErr := s.itemService.GetBagRemainingSlots(ctx, charID)
			if slotErr != nil {
				return slotErr
			}
			if remainingSlots < len(m.Attachments) {
				return pkgerrors.ErrInventoryFull
			}
			allItems, listErr := s.itemService.GetAllItems(ctx, charID)
			if listErr != nil {
				return listErr
			}
			beforeBag = make(map[int64]int, len(allItems))
			for _, it := range allItems {
				if it.SlotType == domainitem.SlotTypeBag {
					beforeBag[it.ID] = it.StackCount
				}
			}
		}

		if m.CODPrice > 0 {
			if _, err := recipient.DeductBasicCurrency(m.CODCurrency, m.CODPrice); err != nil {
				return err
			}
		}

		if m.Money > 0 {
			recipient.AddBasicCurrency(domainchar.BasicCurrencyMoney, m.Money)
		}
		if m.Gold > 0 {
			recipient.AddBasicCurrency(domainchar.BasicCurrencyGold, int64(m.Gold))
		}

		if s.itemService != nil && len(m.Attachments) > 0 {
			for _, att := range m.Attachments {
				cleanProps, meta := domainitem.ExtractTransferMeta(att.Properties)
				itemType := s.resolveItemType(att.TemplateID)
				if meta.HasItemType {
					itemType = meta.ItemType
				}
				spec := appitem.TransferredItemSpec{
					TemplateID:      att.TemplateID,
					ItemType:        itemType,
					StackCount:      att.StackCount,
					IsBound:         att.IsBound,
					ColorCode:       meta.ColorCode,
					HasStarLevel:    meta.HasStarLevel,
					StarLevel:       meta.StarLevel,
					HasEnchantLevel: meta.HasEnchantLv,
					EnchantLevel:    meta.EnchantLevel,
					Durability:      meta.Durability,
					MaxDurability:   meta.MaxDurability,
					Properties:      cleanProps,
				}
				granted, _, addErr := s.itemService.GrantTransferredItem(ctx, charID, spec)
				if addErr != nil {
					rollbackClaim()
					return addErr
				}
				if granted != nil {
					result.GrantedItems = append(result.GrantedItems, granted)
				}
			}
		}

		if m.CODPrice > 0 || m.Money > 0 || m.Gold > 0 {
			if err := s.charRepo.Update(ctx, recipient); err != nil {
				rollbackClaim()
				return err
			}
			recipientUpdated = true
		}
		result.Recipient = recipient
		return nil
	})
	if err != nil {
		rollbackClaim()
		return nil, err
	}
	if locked == nil {
		rollbackClaim()
		return nil, errors.New("mail already claimed or not found")
	}
	if locked.CODPrice > 0 && locked.SenderID > 0 {
		var codMoney int64
		var codGold int
		if locked.CODCurrency == domainchar.BasicCurrencyGold {
			codGold = int(locked.CODPrice)
		} else {
			codMoney = locked.CODPrice
		}
		if _, mailErr := s.SendSystemMail(ctx, locked.SenderID, "Thanh toán COD: "+locked.Title, "Người nhận đã thanh toán thư thu phí.", codMoney, codGold, nil); mailErr != nil {
			if _, retryErr := s.SendSystemMail(ctx, locked.SenderID, "Thanh toán COD: "+locked.Title, "Người nhận đã thanh toán thư thu phí.", codMoney, codGold, nil); retryErr != nil {
				s.logger.Error("Failed to send COD payout mail",
					zap.Int64("mail_id", mailID),
					zap.Int64("sender_id", locked.SenderID),
					zap.Int64("cod_money", codMoney),
					zap.Int("cod_gold", codGold),
					zap.Error(retryErr))
			}
		}
	}
	return &result, nil
}

func (s *Service) DeleteMail(ctx context.Context, charID, mailID int64) (int64, error) {
	existing, err := s.mailRepo.GetByID(ctx, mailID, charID)
	if err != nil {
		return 0, err
	}
	if existing == nil {
		return 0, nil
	}
	if existing.SenderID > 0 && !existing.AttachmentsClaimed && (existing.Money > 0 || existing.Gold > 0 || len(existing.Attachments) > 0) {
		claimed, claimErr := s.mailRepo.ClaimWithLock(ctx, mailID, charID, nil)
		if claimErr == nil && claimed != nil {
			if _, sendErr := s.SendSystemMail(
				ctx,
				claimed.SenderID,
				"Thư bị trả lại: "+claimed.Title,
				"Người nhận đã xóa thư chưa nhận vật phẩm/tiền.",
				claimed.Money,
				claimed.Gold,
				claimed.Attachments,
			); sendErr != nil {
				return 0, sendErr
			}
		}
	}
	deleted, err := s.mailRepo.Delete(ctx, mailID, charID)
	if err != nil || !deleted {
		return 0, err
	}
	return mailID, nil
}

func (s *Service) DeleteMails(ctx context.Context, charID int64, mailIDs []int64) ([]int64, error) {
	deleted := make([]int64, 0, len(mailIDs))
	for _, id := range mailIDs {
		delID, err := s.DeleteMail(ctx, charID, id)
		if err == nil && delID > 0 {
			deleted = append(deleted, delID)
		}
	}
	return deleted, nil
}

func (s *Service) resolveItemType(templateID int) domainitem.ItemType {
	if s.gameData != nil {
		if tpl := s.gameData.GetItem(templateID); tpl != nil {
			switch int(tpl.Type) {
			case 1:
				return domainitem.ItemTypeConsumable
			case 2:
				return domainitem.ItemTypeEquipment
			case 3:
				return domainitem.ItemTypeMaterial
			case 4:
				return domainitem.ItemTypeQuest
			}
		}
		if eq := s.gameData.GetEquipment(templateID); eq != nil {
			return domainitem.ItemTypeEquipment
		}
	}
	return domainitem.ItemTypeMaterial
}

func cloneProps(src map[string]interface{}) map[string]interface{} {
	if len(src) == 0 {
		return nil
	}
	out := make(map[string]interface{}, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}
