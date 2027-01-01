// Red-first FIX_115 Track C Review Round 2 tests for S1 template color handling, DB sweep, S2 top-level vs JSON precedence, and S3 wing color lowering.
package adminhttp

import (
	"bufio"
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
)

func openFix115R2TestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dbURL := os.Getenv("TEST_DB_URL")
	if dbURL == "" {
		dbURL = os.Getenv("DATABASE_URL")
	}
	if dbURL == "" {
		envPath := filepath.Join("..", "..", "..", "docker", ".env")
		f, err := os.Open(envPath)
		if err != nil {
			t.Skipf("docker/.env unavailable: %v", err)
		}
		defer f.Close()
		var pass, port string
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if strings.HasPrefix(line, "POSTGRES_PASSWORD=") {
				pass = strings.Trim(strings.TrimPrefix(line, "POSTGRES_PASSWORD="), `"'`)
			}
			if strings.HasPrefix(line, "POSTGRES_DIRECT_PORT=") {
				port = strings.Trim(strings.TrimPrefix(line, "POSTGRES_DIRECT_PORT="), `"'`)
			}
		}
		if pass == "" {
			t.Skip("POSTGRES_PASSWORD missing in docker/.env")
		}
		if port == "" {
			port = "54322"
		}
		dbURL = fmt.Sprintf("postgresql://postgres:%s@127.0.0.1:%s/postgres?sslmode=disable", pass, port)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Skipf("postgres unavailable: %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Skipf("postgres ping failed: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestFix115R2_S1DefaultSendHighColorCodeAndColorOnly(t *testing.T) {
	srv, repo := newFix115TestServer(nil)
	tplProv := srv.templateProvider.(*expiryTestTemplateProvider)
	tplProv.items[9006] = &models.ItemTemplateTemplate{ID: 9006, Name: "Test CC6", Kind: 5, Type: 501, StackMax: 10, ColorCode: 6}
	tplProv.items[9020] = &models.ItemTemplateTemplate{ID: 9020, Name: "Test CC20", Kind: 5, Type: 509, StackMax: 10, ColorCode: 20}
	tplProv.items[9180] = &models.ItemTemplateTemplate{ID: 9180, Name: "Test CC180", Kind: 5, Type: 550, StackMax: 10, ColorCode: 180}
	tplProv.items[9003] = &models.ItemTemplateTemplate{ID: 9003, Name: "Test ColorOnly3", Kind: 5, Type: 550, StackMax: 10, ColorCode: 0, Color: 3}

	cases := []struct {
		name          string
		itemID        int
		expectedColor int
	}{
		{"colorCode6", 9006, domainitem.EquipmentDisplayColorFromColorCode(6)},
		{"colorCode20", 9020, domainitem.EquipmentDisplayColorFromColorCode(20)},
		{"colorCode180", 9180, domainitem.EquipmentDisplayColorFromColorCode(180)},
		{"colorOnly3", 9003, domainitem.EquipmentDisplayColorFromColorCode(3)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := len(repo.items)
			rec := postSendItemJSON(srv, map[string]interface{}{
				"playerId": 101, "itemId": tc.itemID, "templateTableId": 29, "count": 1,
			})
			if rec.Code != http.StatusOK {
				t.Fatalf("%s: expected 200, got %d body=%s", tc.name, rec.Code, rec.Body.String())
			}
			if len(repo.items) != before+1 {
				t.Fatalf("%s: expected created item", tc.name)
			}
			got := repo.items[len(repo.items)-1].Properties["color"]
			if got != tc.expectedColor {
				t.Fatalf("%s: expected Properties.color=%d, got %#v", tc.name, tc.expectedColor, got)
			}
		})
	}
}

func TestFix115R2_S1SweepAllDBTemplatesDefaultSend(t *testing.T) {
	pool := openFix115R2TestPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	tplProv := &expiryTestTemplateProvider{
		equips: make(map[int]*models.EquiptTemplateTemplate),
		items:  make(map[int]*models.ItemTemplateTemplate),
	}

	eqRows, err := pool.Query(ctx, `
		SELECT id, COALESCE(name, ''), COALESCE(kind, 0)::double precision, COALESCE(type, 0)::double precision,
			COALESCE(position, 0)::double precision, COALESCE(stack_max, 0)::double precision,
			COALESCE(single_flag, 0)::double precision, COALESCE(bind_type, 0)::double precision,
			COALESCE(color_code, 0)::double precision, COALESCE(color, 0)::double precision,
			COALESCE(endure_max, 0)::double precision, COALESCE(hole_num, 0)::double precision,
			COALESCE(bind_prop_num, 0)::double precision, COALESCE(t, 0)::double precision,
			COALESCE(main_prop1, 0)::double precision, COALESCE(main_prop2, 0)::double precision,
			COALESCE(main_prop_num1, 0)::double precision, COALESCE(main_prop_num2, 0)::double precision,
			COALESCE(prop1, 0)::double precision, COALESCE(prop2, 0)::double precision,
			COALESCE(prop_num1, 0)::double precision, COALESCE(prop_num2, 0)::double precision,
			COALESCE(active_prop_type, 0)::double precision, COALESCE(active_prop_num, 0)::double precision
		FROM data.data_tbl_equipt_template
		ORDER BY id
	`)
	if err != nil {
		t.Fatalf("query equipt_template: %v", err)
	}
	defer eqRows.Close()

	var eqIDs []int
	for eqRows.Next() {
		m := &models.EquiptTemplateTemplate{}
		if err := eqRows.Scan(
			&m.ID, &m.Name, &m.Kind, &m.Type, &m.Position, &m.StackMax, &m.SingleFlag,
			&m.BindType, &m.ColorCode, &m.Color, &m.EndureMax, &m.HoleNum, &m.BindPropNum,
			&m.T, &m.MainProp1, &m.MainProp2, &m.MainPropNum1, &m.MainPropNum2,
			&m.Prop1, &m.Prop2, &m.PropNum1, &m.PropNum2, &m.ActivePropType, &m.ActivePropNum,
		); err != nil {
			t.Fatalf("scan equipt_template: %v", err)
		}
		tplProv.equips[int(m.ID)] = m
		eqIDs = append(eqIDs, int(m.ID))
	}
	if err := eqRows.Err(); err != nil {
		t.Fatalf("equipt rows err: %v", err)
	}

	itRows, err := pool.Query(ctx, `
		SELECT id, COALESCE(name, ''), COALESCE(kind, 0)::double precision, COALESCE(type, 0)::double precision,
			COALESCE(stack_max, 0)::double precision, COALESCE(single_flag, 0)::double precision,
			COALESCE(bind_type, 0)::double precision, COALESCE(color_code, 0)::double precision,
			COALESCE(color, 0)::double precision, COALESCE(t, 0)::double precision,
			COALESCE(prop_type, 0)::double precision, COALESCE(propl_num, 0)::double precision
		FROM data.data_tbl_item_template
		ORDER BY id
	`)
	if err != nil {
		t.Fatalf("query item_template: %v", err)
	}
	defer itRows.Close()

	var itIDs []int
	for itRows.Next() {
		m := &models.ItemTemplateTemplate{}
		if err := itRows.Scan(
			&m.ID, &m.Name, &m.Kind, &m.Type, &m.StackMax, &m.SingleFlag,
			&m.BindType, &m.ColorCode, &m.Color, &m.T, &m.PropType, &m.ProplNum,
		); err != nil {
			t.Fatalf("scan item_template: %v", err)
		}
		tplProv.items[int(m.ID)] = m
		itIDs = append(itIDs, int(m.ID))
	}
	if err := itRows.Err(); err != nil {
		t.Fatalf("item rows err: %v", err)
	}

	srv := &Server{logger: zap.NewNop(), templateProvider: tplProv}
	var failures []string

	for _, id := range eqIDs {
		tpl, err := srv.resolveSendItemTemplate(id, 19)
		if err != nil {
			failures = append(failures, fmt.Sprintf("table=19 id=%d resolve: %v", id, err))
			continue
		}
		inst := buildAdminSendItemInstance(101, 0, 1, tpl, nil, defaultBoundFromTemplate(tpl.BindType), tpl.ColorCode, "")
		if err := validateAdminItemProperties(tpl, inst.Properties, nil, tplProv); err != nil {
			failures = append(failures, fmt.Sprintf("table=19 id=%d kind=%d type=%d colorCode=%d color=%v: %v", id, tpl.Kind, tpl.TemplateType, tpl.ColorCode, inst.Properties["color"], err))
		}
	}

	for _, id := range itIDs {
		tpl, err := srv.resolveSendItemTemplate(id, 29)
		if err != nil {
			failures = append(failures, fmt.Sprintf("table=29 id=%d resolve: %v", id, err))
			continue
		}
		inst := buildAdminSendItemInstance(101, 0, 1, tpl, nil, defaultBoundFromTemplate(tpl.BindType), tpl.ColorCode, "")
		if err := validateAdminItemProperties(tpl, inst.Properties, nil, tplProv); err != nil {
			failures = append(failures, fmt.Sprintf("table=29 id=%d kind=%d type=%d colorCode=%d color=%v: %v", id, tpl.Kind, tpl.TemplateType, tpl.ColorCode, inst.Properties["color"], err))
		}
	}

	t.Logf("DB sweep checked equipt=%d item=%d total=%d failures=%d", len(eqIDs), len(itIDs), len(eqIDs)+len(itIDs), len(failures))
	if len(failures) > 0 {
		limit := len(failures)
		if limit > 15 {
			limit = 15
		}
		t.Fatalf("%d templates rejected (first %d): %s", len(failures), limit, strings.Join(failures[:limit], "; "))
	}
}

func TestFix115R2_S1ItemColorScalesVsMaterial(t *testing.T) {
	srv, repo := newFix115TestServer(nil)
	for color := 1; color <= 5; color++ {
		before := len(repo.items)
		rec := postSendItemJSON(srv, map[string]interface{}{
			"playerId": 101, "itemId": 5003, "templateTableId": 29, "count": 1,
			"options": map[string]interface{}{"color": color},
		})
		if rec.Code != http.StatusOK {
			t.Fatalf("regular item color=%d: expected 200, got %d body=%s", color, rec.Code, rec.Body.String())
		}
		if len(repo.items) != before+1 {
			t.Fatalf("regular item color=%d: expected created item", color)
		}
		want := domainitem.EquipmentDisplayColorFromColorCode(color)
		if got := repo.items[len(repo.items)-1].Properties["color"]; got != want {
			t.Fatalf("regular item color=%d: expected Properties.color=%d, got %#v", color, want, got)
		}
	}

	before := len(repo.items)
	rec := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 5001, "templateTableId": 29, "count": 1,
		"options": map[string]interface{}{"color": 5},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("material color=5: expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	mat := repo.items[before]
	if got := mat.Properties["color"]; got != 5 {
		t.Fatalf("material color=5: expected Properties.color=5, got %#v", got)
	}
	if got := mat.ToDTO()["color"]; got != 5 {
		t.Fatalf("material color=5: expected DTO color=5, got %#v", got)
	}
}

func TestFix115R2_S2TopLevelWinsOverUnchangedJSON(t *testing.T) {
	cases := []struct {
		name  string
		field string
		val   int
		check func(t *testing.T, it *domainitem.Item)
	}{
		{"starLevel", "starLevel", 7, func(t *testing.T, it *domainitem.Item) {
			dto := it.ToDTO()
			if it.StarLevel != 7 || dto["upgradeNum"] != 7 {
				t.Fatalf("expected StarLevel=7 DTO upgradeNum=7, got %d / %#v", it.StarLevel, dto["upgradeNum"])
			}
		}},
		{"colorCode", "colorCode", 5, func(t *testing.T, it *domainitem.Item) {
			dto := it.ToDTO()
			if it.ColorCode != 5 || dto["colorCode"] != 5 || dto["color"] != 4 {
				t.Fatalf("expected ColorCode=5 DTO colorCode=5 color=4, got %d / %#v / %#v", it.ColorCode, dto["colorCode"], dto["color"])
			}
		}},
		{"preNameType", "preNameType", 5, func(t *testing.T, it *domainitem.Item) {
			if dto := it.ToDTO(); dto["preNameType"] != 5 {
				t.Fatalf("expected DTO preNameType=5, got %#v", dto["preNameType"])
			}
		}},
	}

	for _, replace := range []bool{false, true} {
		mode := "merge"
		if replace {
			mode = "replace"
		}
		for _, tc := range cases {
			t.Run(tc.name+"_"+mode, func(t *testing.T) {
				srv, repo := newFix115TestServer(nil)
				it := domainitem.NewItem(101, 1001, domainitem.ItemTypeEquipment, domainitem.SlotTypeBag, 0)
				it.ID = 60
				it.ColorCode = 3
				it.StarLevel = 2
				it.Properties = map[string]interface{}{"upgradeNum": 2, "colorCode": 3, "color": 2, "preNameType": 1, "quality": 5}
				repo.items = append(repo.items, it)

				rec := postUpdateItemJSON(srv, map[string]interface{}{
					"instanceId": 60, tc.field: tc.val, "replaceProperties": replace,
					"properties": map[string]interface{}{"upgradeNum": 2, "colorCode": 3, "color": 2, "preNameType": 1, "quality": 5},
				})
				if rec.Code != http.StatusOK {
					t.Fatalf("%s/%s: expected 200, got %d body=%s", tc.name, mode, rec.Code, rec.Body.String())
				}
				tc.check(t, repo.items[0])
			})
		}
	}
}

func TestFix115R2_S2ConflictsAndS3WingColorLower(t *testing.T) {
	t.Run("preNameTypeConflict", func(t *testing.T) {
		srv, repo := newFix115TestServer(nil)
		it := domainitem.NewItem(101, 1001, domainitem.ItemTypeEquipment, domainitem.SlotTypeBag, 0)
		it.ID = 61
		it.ColorCode = 3
		it.Properties = map[string]interface{}{"preNameType": 1, "colorCode": 3, "color": 2}
		repo.items = append(repo.items, it)

		rec := postUpdateItemJSON(srv, map[string]interface{}{
			"instanceId":  61,
			"preNameType": 5,
			"properties":  map[string]interface{}{"preNameType": 2},
		})
		if rec.Code != http.StatusBadRequest || repo.updateCount != 0 {
			t.Fatalf("expected 400 with 0 updates, got %d updates=%d body=%s", rec.Code, repo.updateCount, rec.Body.String())
		}
	})

	for _, tc := range []struct {
		name  string
		props map[string]interface{}
	}{
		{"colorOnly", map[string]interface{}{"color": 4}},
		{"colorWithUnchangedColorCode", map[string]interface{}{"colorCode": 3, "color": 4}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv, repo := newFix115TestServer(nil)
			it := domainitem.NewItem(101, 1001, domainitem.ItemTypeEquipment, domainitem.SlotTypeBag, 0)
			it.ID = 62
			it.ColorCode = 3
			it.Properties = map[string]interface{}{"colorCode": 3, "color": 2}
			repo.items = append(repo.items, it)

			rec := postUpdateItemJSON(srv, map[string]interface{}{
				"instanceId": 62,
				"properties": tc.props,
			})
			if rec.Code != http.StatusBadRequest || repo.updateCount != 0 {
				t.Fatalf("%s: expected 400 with 0 updates, got %d updates=%d body=%s", tc.name, rec.Code, repo.updateCount, rec.Body.String())
			}
		})
	}

	for _, tc := range []struct {
		name    string
		payload map[string]interface{}
	}{
		{"topLevelColorCode0", map[string]interface{}{"instanceId": 63, "colorCode": 0}},
		{"topLevelColorCode0WithOldJSON", map[string]interface{}{"instanceId": 63, "colorCode": 0, "properties": map[string]interface{}{"colorCode": 4, "color": 4, "holeNum": 55}}},
		{"jsonColorCode0", map[string]interface{}{"instanceId": 63, "properties": map[string]interface{}{"colorCode": 0}}},
	} {
		t.Run("wingLower55_"+tc.name, func(t *testing.T) {
			srv, repo := newFix115TestServer(nil)
			wing := domainitem.NewItem(101, 3001, domainitem.ItemTypeEquipment, domainitem.SlotTypeBag, 0)
			wing.ID = 63
			wing.ColorCode = 4
			wing.Properties = map[string]interface{}{"colorCode": 4, "color": 4, "holeNum": 55}
			repo.items = append(repo.items, wing)

			rec := postUpdateItemJSON(srv, tc.payload)
			if rec.Code != http.StatusBadRequest || repo.updateCount != 0 {
				t.Fatalf("%s: expected 400 with 0 updates, got %d updates=%d body=%s", tc.name, rec.Code, repo.updateCount, rec.Body.String())
			}
		})
	}
}
