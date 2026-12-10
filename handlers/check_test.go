package handlers

import (
	"encoding/json"
	"testing"

	"github.com/dgraph-io/badger/v4"
)

func TestUpdateHighScoresSkipsErroredGrades(t *testing.T) {
	db, err := badger.Open(badger.DefaultOptions("").WithInMemory(true).WithLogger(nil))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	update := func(repo string, average float64, didError bool) {
		t.Helper()
		resp := checksResp{Average: average, Files: 100, DidError: didError}
		if err := db.Update(func(txn *badger.Txn) error {
			return updateHighScores(txn, resp, repo)
		}); err != nil {
			t.Fatal(err)
		}
	}
	scores := func() map[string]float64 {
		t.Helper()
		got := map[string]float64{}
		err := db.View(func(txn *badger.Txn) error {
			item, err := txn.Get([]byte("scores"))
			if err != nil {
				return err
			}
			return item.Value(func(val []byte) error {
				var h ScoreHeap
				if err := json.Unmarshal(val, &h); err != nil {
					return err
				}
				for _, s := range h {
					got[s.Repo] = s.Score
				}
				return nil
			})
		})
		if err != nil {
			t.Fatal(err)
		}
		return got
	}

	update("github.com/foo/listed", 0.9, false)
	update("github.com/foo/errored", 1.0, true)
	if got := scores(); len(got) != 1 || got["github.com/foo/listed"] != 90 {
		t.Fatalf("scores = %v, want only github.com/foo/listed at 90", got)
	}

	update("github.com/foo/listed", 1.0, true)
	if got := scores(); len(got) != 1 || got["github.com/foo/listed"] != 90 {
		t.Errorf("scores = %v, want the listed repo kept at its last full grade of 90", got)
	}
}

func TestIsCached(t *testing.T) {
	db, err := badger.Open(badger.DefaultOptions("").WithInMemory(true).WithLogger(nil))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	if isCached(db, "github.com/foo/bar") {
		t.Error("isCached on an empty database = true, want false")
	}
	if err := db.Update(func(txn *badger.Txn) error {
		return txn.Set([]byte(RepoPrefix+"github.com/foo/bar"), []byte("{}"))
	}); err != nil {
		t.Fatal(err)
	}
	if !isCached(db, "github.com/foo/bar") {
		t.Error("isCached after saving the repo = false, want true")
	}
	if isCached(db, "github.com/foo/other") {
		t.Error("isCached for another repo = true, want false")
	}
}
