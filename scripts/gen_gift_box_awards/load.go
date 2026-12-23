// Loads the game templates through the same repository and cache the server uses.
package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/config"
	"mcgame-server/internal/infrastructure/persistence/postgres"

	"go.uber.org/zap"
)

const seedRowIDBase = 300000

type world struct {
	items     []*models.ItemTemplateTemplate
	itemByID  map[int]*models.ItemTemplateTemplate
	equips    []*models.EquiptTemplateTemplate
	equipByID map[int]*models.EquiptTemplateTemplate
	petNames  map[int]string
	petAlias  map[string]int
	awards    map[int][]*models.ItemAwardTemplate
}

func databaseConfig() (config.DatabaseConfig, error) {
	cfg := config.DatabaseConfig{Host: "127.0.0.1", Port: 54322, User: "postgres", Database: "postgres", SSLMode: "disable", MaxConnections: 4}
	if dsn := strings.TrimSpace(os.Getenv("DATABASE_URL")); dsn != "" {
		u, err := url.Parse(dsn)
		if err != nil || u.User == nil {
			return cfg, errors.New("DATABASE_URL is not a valid postgres URL")
		}
		password, _ := u.User.Password()
		cfg.Host, cfg.User, cfg.Password = u.Hostname(), u.User.Username(), url.QueryEscape(password)
		cfg.Database = strings.TrimPrefix(u.Path, "/")
		if port, err := strconv.Atoi(u.Port()); err == nil {
			cfg.Port = port
		}
		return cfg, nil
	}
	f, err := os.Open("docker/.env")
	if err != nil {
		return cfg, errors.New("DATABASE_URL is empty and docker/.env cannot be opened")
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		key, value, ok := strings.Cut(strings.TrimSpace(scanner.Text()), "=")
		if !ok {
			continue
		}
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		switch strings.TrimSpace(key) {
		case "POSTGRES_PASSWORD":
			cfg.Password = url.QueryEscape(value)
		case "POSTGRES_DIRECT_PORT":
			if port, err := strconv.Atoi(value); err == nil {
				cfg.Port = port
			}
		}
	}
	if cfg.Password == "" {
		return cfg, errors.New("POSTGRES_PASSWORD not found in docker/.env")
	}
	return cfg, scanner.Err()
}

func loadWorld(ctx context.Context) (*world, error) {
	cfg, err := databaseConfig()
	if err != nil {
		return nil, err
	}
	logger := zap.NewNop()
	db, err := postgres.NewDatabase(cfg, logger)
	if err != nil {
		return nil, errors.New("cannot connect to the compose database")
	}
	defer db.Close()

	mgr := gamedata.NewManager(postgres.NewGameDataRepository(db), logger)
	if err := mgr.LoadAll(ctx); err != nil {
		return nil, err
	}
	w := buildWorld(mgr)
	if len(w.items) == 0 || len(w.equips) == 0 || len(w.petAlias) == 0 {
		return nil, fmt.Errorf("incomplete templates: %d items, %d equips, %d pets", len(w.items), len(w.equips), len(w.petAlias))
	}
	return w, nil
}

func buildWorld(mgr *gamedata.Manager) *world {
	w := &world{
		itemByID:  make(map[int]*models.ItemTemplateTemplate),
		equipByID: make(map[int]*models.EquiptTemplateTemplate),
		petNames:  make(map[int]string),
		petAlias:  appitem.PetAliasIndex(mgr),
		awards:    make(map[int][]*models.ItemAwardTemplate),
	}
	for _, it := range mgr.GetAllItems() {
		if it != nil && it.ID > 0 && strings.TrimSpace(it.Name) != "" {
			w.items = append(w.items, it)
			w.itemByID[int(it.ID)] = it
			if rows := mgr.GetItemAwardsByItemID(int(it.ID)); len(rows) > 0 {
				w.awards[int(it.ID)] = rows
			}
		}
	}
	for _, eq := range mgr.GetAllEquipment() {
		if eq != nil && eq.ID > 0 && strings.TrimSpace(eq.Name) != "" {
			w.equips = append(w.equips, eq)
			w.equipByID[int(eq.ID)] = eq
		}
	}
	for _, id := range w.petAlias {
		if c := mgr.GetCreature(id); c != nil {
			w.petNames[id] = strings.TrimSpace(c.Name)
		}
	}
	sort.Slice(w.items, func(i, j int) bool { return w.items[i].ID < w.items[j].ID })
	sort.Slice(w.equips, func(i, j int) bool { return w.equips[i].ID < w.equips[j].ID })
	return w
}

func (w *world) originalAwards(itemID int) []*models.ItemAwardTemplate {
	var rows []*models.ItemAwardTemplate
	for _, row := range w.awards[itemID] {
		if row != nil && row.ID < seedRowIDBase {
			rows = append(rows, row)
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].ID < rows[j].ID })
	return rows
}
