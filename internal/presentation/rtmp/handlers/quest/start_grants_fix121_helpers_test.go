// Helpers for FIX_121 quest start grant tests.
package quest

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
	"time"

	appitem "mcgame-server/internal/application/item"
	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type fix121SeedGrant struct {
	itemID int
	qty    int
}

func loadFix121SeedGrants(t *testing.T) map[int]fix121SeedGrant {
	t.Helper()
	out := make(map[int]fix121SeedGrant)
	path := filepath.Join("..", "..", "..", "..", "..", "supabase", "seeds", "zzz_fix121_quest_start_grants.sql")
	raw, err := os.ReadFile(path)
	if err != nil {
		return out
	}
	re := regexp.MustCompile(`\((\d+),\s*(\d+),\s*(\d+)\)`)
	for _, m := range re.FindAllStringSubmatch(string(raw), -1) {
		qid, _ := strconv.Atoi(m[1])
		itemID, _ := strconv.Atoi(m[2])
		qty, _ := strconv.Atoi(m[3])
		out[qid] = fix121SeedGrant{itemID: itemID, qty: qty}
	}
	return out
}

type fix121Bench struct {
	manager  *gamedata.Manager
	charRepo *lifecycleTestCharacterRepo
	itemRepo *lifecycleTestItemRepo
	questRep *lifecycleTestQuestRepo
	itemSvc  *appitem.Service
	questSvc *appquest.Service
	handler  *Handler
	tr       *notifyTestTransport
	ctx      *infrartmp.RPCContext
}

func newFix121Bench(t *testing.T, char *domainchar.Character, itemRepoOverride domainitem.Repository) *fix121Bench {
	t.Helper()
	logger := zap.NewNop()
	manager := gamedata.NewManager(nil, logger)
	charRepo := &lifecycleTestCharacterRepo{char: char}
	baseItemRepo := newLifecycleTestItemRepo()
	var itemRepo domainitem.Repository = baseItemRepo
	if itemRepoOverride != nil {
		itemRepo = itemRepoOverride
	}
	questRepo := newLifecycleTestQuestRepo()
	itemSvc := appitem.NewService(itemRepo, logger)
	questSvc := appquest.NewService(questRepo, logger)
	itemSvc.SetGameDataManager(manager)
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetQuestService(questSvc)
	questSvc.SetGameDataManager(manager)
	questSvc.SetCharacterRepository(charRepo)
	questSvc.SetItemService(itemSvc)
	handler := NewHandler(questSvc, logger)
	handler.SetItemService(itemSvc)
	handler.SetGameDataManager(manager)
	tr := &notifyTestTransport{}
	conn := infrartmp.NewConnection(1, nil, nil, logger)
	conn.SetTransport(tr)
	ctx := &infrartmp.RPCContext{
		Context:     context.Background(),
		CharacterID: strconv.FormatInt(char.ID, 10),
		Connection:  conn,
		Timestamp:   time.Now(),
	}
	return &fix121Bench{
		manager: manager, charRepo: charRepo, itemRepo: baseItemRepo, questRep: questRepo,
		itemSvc: itemSvc, questSvc: questSvc, handler: handler, tr: tr, ctx: ctx,
	}
}

func (b *fix121Bench) loadTables(t *testing.T, quests []models.QuestTemplate, pres []models.QuestPreTemplate, reqs []models.QuestRequireTemplate, awds []models.QuestAwardTemplate, items []models.ItemTemplateTemplate) {
	t.Helper()
	loadRaw := func(table string, raw []json.RawMessage) {
		if len(raw) == 0 {
			return
		}
		if err := b.manager.GetCache().LoadTable(table, raw); err != nil {
			t.Fatalf("load %s: %v", table, err)
		}
	}
	qRaw := make([]json.RawMessage, 0, len(quests))
	for _, q := range quests {
		qRaw = append(qRaw, mustLifecycleJSON(t, q))
	}
	pRaw := make([]json.RawMessage, 0, len(pres))
	for _, p := range pres {
		pRaw = append(pRaw, mustLifecycleJSON(t, p))
	}
	rRaw := make([]json.RawMessage, 0, len(reqs))
	for _, r := range reqs {
		rRaw = append(rRaw, mustLifecycleJSON(t, r))
	}
	aRaw := make([]json.RawMessage, 0, len(awds))
	for _, a := range awds {
		aRaw = append(aRaw, mustLifecycleJSON(t, a))
	}
	iRaw := make([]json.RawMessage, 0, len(items))
	for _, it := range items {
		iRaw = append(iRaw, mustLifecycleJSON(t, it))
	}
	loadRaw(models.TableQuest, qRaw)
	loadRaw(models.TableQuestPre, pRaw)
	loadRaw(models.TableQuestRequire, rRaw)
	loadRaw(models.TableQuestAward, aRaw)
	loadRaw(models.TableItemTemplate, iRaw)
}

func (b *fix121Bench) questBagCount(t *testing.T, templateID int) int {
	t.Helper()
	items, err := b.itemRepo.FindByCharacterAndSlotType(context.Background(), b.charRepo.char.ID, domainitem.SlotTypeQuestBag)
	if err != nil {
		t.Fatalf("find quest bag: %v", err)
	}
	total := 0
	for _, it := range items {
		if it.TemplateID == templateID {
			total += it.StackCount
		}
	}
	return total
}

func (b *fix121Bench) carriedCount(t *testing.T, templateID int) int {
	t.Helper()
	n, err := b.itemSvc.CountCarriedItemsByTemplate(context.Background(), b.charRepo.char.ID, templateID, domainitem.TableItemTemplate, -1)
	if err != nil {
		t.Fatalf("count carried %d: %v", templateID, err)
	}
	return n
}

type failingQuestBagRepo struct {
	*lifecycleTestItemRepo
}

func (r *failingQuestBagRepo) Create(ctx context.Context, it *domainitem.Item) error {
	if it.SlotType == domainitem.SlotTypeQuestBag {
		return pkgerrors.ErrInventoryFull
	}
	return r.lifecycleTestItemRepo.Create(ctx, it)
}
