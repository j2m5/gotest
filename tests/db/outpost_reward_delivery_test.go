package db_test

import (
	"fmt"
	"testing"
	"time"

	"gotest/internal/db"
)

func TestOutpostRewardFailureIsolatedAndRetryIsAtomic(t *testing.T) {
	f := newInvasionFixture(t, 12, time.Hour)
	post := installManaanOutposts(t, f.ctx, f.s)
	// Exercise delivery with real capture receipts. Two allies contribute, then
	// the finisher receives their own award while the other two await delivery.
	mustExec(t, f.ctx, f.s, `UPDATE characters SET class_id=c.class_id,faction_id=c.faction_id
 FROM characters c WHERE c.id=1 AND characters.id IN (2,3)`)
	repo := db.NewOutpostRepository(f.s.pool)
	for _, id := range []int{2, 3} {
		a, in := influenceInput(t, f, id, "platform_control", fmt.Sprintf("ally-%d", id))
		r, err := repo.Strike(f.ctx, a, in)
		if err != nil || r.Captured {
			t.Fatalf("ally strike: %+v %v", r, err)
		}
	}
	mustExec(t, f.ctx, f.s, `UPDATE outpost_rounds SET hp=1 WHERE outpost_id=$1 AND captured_at IS NULL`, post)
	influenceCapture(t, f, 1, "platform_control", "finish")
	var round int64
	if err := f.s.pool.QueryRow(f.ctx, `SELECT round_id FROM outpost_rewards WHERE character_id=2`).Scan(&round); err != nil {
		t.Fatal(err)
	}
	// Simulate an error after the XP award but before the wallet is credited.
	mustExec(t, f.ctx, f.s, `CREATE FUNCTION fail_test_outpost_credit() RETURNS trigger LANGUAGE plpgsql AS $$
 BEGIN
 IF NEW.source='outpost' AND NEW.wallet_id=(SELECT id FROM wallets WHERE character_id=2 AND currency='credits') THEN RAISE EXCEPTION 'fixture credit failure'; END IF;
 RETURN NEW;
 END $$;
 CREATE TRIGGER fail_test_outpost_credit BEFORE INSERT ON wallet_entries FOR EACH ROW EXECUTE FUNCTION fail_test_outpost_credit()`)
	if worked, err := repo.DeliverNextReward(f.ctx); !worked || err == nil {
		t.Fatalf("first attempt: %v %v", worked, err)
	}
	if worked, err := repo.DeliverNextReward(f.ctx); !worked || err != nil {
		t.Fatalf("healthy ally stalled: %v %v", worked, err)
	}
	assertReward := func(characterID int, want bool) {
		t.Helper()
		var delivered, xp, credits bool
		key := fmt.Sprintf("outpost:%d:%d", round, characterID)
		if err := f.s.pool.QueryRow(f.ctx, `SELECT delivered_at IS NOT NULL,
 EXISTS(SELECT 1 FROM character_experience_rewards WHERE character_id=$2 AND reward_key=$3),
 EXISTS(SELECT 1 FROM wallet_entries WHERE source='outpost' AND operation_key=$3)
 FROM outpost_rewards WHERE round_id=$1 AND character_id=$2`, round, characterID, key).Scan(&delivered, &xp, &credits); err != nil {
			t.Fatal(err)
		}
		if delivered != want || xp != want || credits != want {
			t.Fatalf("character %d delivered/XP/credits %v/%v/%v", characterID, delivered, xp, credits)
		}
	}
	assertReward(2, false)
	assertReward(3, true)
	mustExec(t, f.ctx, f.s, `DROP TRIGGER fail_test_outpost_credit ON wallet_entries`)
	mustExec(t, f.ctx, f.s, `UPDATE outpost_rewards SET retry_at=clock_timestamp() WHERE character_id=2`)
	if worked, err := db.NewOutpostRepository(f.s.pool).DeliverNextReward(f.ctx); !worked || err != nil {
		t.Fatalf("retry: %v %v", worked, err)
	}
	assertReward(2, true)
	if worked, err := repo.DeliverNextReward(f.ctx); worked || err != nil {
		t.Fatalf("duplicate payment: %v %v", worked, err)
	}
}
