package db_test

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"

	"gotest/internal/character"
	"gotest/internal/db"
	"gotest/internal/inventory"
)

func TestInventoryPaginatesOwnInstancesWithoutPrecisionLoss(t *testing.T) {
	s, ctx, actor, _ := merchantFixture(t, 0)
	service := inventory.NewService(db.NewInventoryRepository(s.pool))
	empty, err := service.List(ctx, actor, 1, 0)
	if err != nil || empty.Items == nil || len(empty.Items) != 0 || empty.NextCursor != nil {
		t.Fatalf("empty: %+v %v", empty, err)
	}
	mustExec(t, ctx, s, `ALTER SEQUENCE character_items_id_seq RESTART WITH 9007199254740993;
 INSERT INTO character_items(character_id,item_template_id) SELECT 1,t.id FROM item_templates t CROSS JOIN generate_series(1,23) WHERE t.code='sith_warrior_vendor_chest';
 INSERT INTO character_items(character_id,item_template_id) SELECT 2,id FROM item_templates WHERE code='jedi_consular_vendor_chest'`)
	first, err := service.List(ctx, actor, 1, 0)
	if err != nil || len(first.Items) != 20 || first.NextCursor == nil {
		t.Fatalf("page: %+v %v", first, err)
	}
	cursor, err := strconv.ParseInt(*first.NextCursor, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.List(ctx, actor, 1, cursor)
	if err != nil || len(second.Items) != 3 || second.NextCursor != nil {
		t.Fatalf("last: %+v %v", second, err)
	}
	ids := map[int64]bool{}
	for _, page := range []*inventory.List{first, second} {
		for _, entry := range page.Items {
			if ids[entry.ID] || entry.ID < 9007199254740993 || entry.Template.Code != "sith_warrior_vendor_chest" {
				t.Fatalf("invalid entry: %+v", entry)
			}
			ids[entry.ID] = true
		}
	}
	encoded, err := json.Marshal(first)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "source_") || !strings.Contains(string(encoded), `"id":"9007199254741015"`) {
		t.Fatalf("private fields or rounded id: %s", encoded)
	}
	mustExec(t, ctx, s, `UPDATE users SET character_id=2 WHERE id=1`)
	if _, err = service.List(ctx, actor, 1, 0); !errors.Is(err, character.ErrSelectionChanged) {
		t.Fatalf("stale selection: %v", err)
	}
	other, err := service.List(ctx, actor, 2, 0)
	if err != nil || len(other.Items) != 1 {
		t.Fatalf("second character: %+v %v", other, err)
	}
	actor.UserID = 2
	if _, err = service.List(ctx, actor, 2, 0); !errors.Is(err, character.ErrUnauthenticated) {
		t.Fatalf("foreign actor: %v", err)
	}
}
