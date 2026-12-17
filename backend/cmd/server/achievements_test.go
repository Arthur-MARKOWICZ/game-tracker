package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sort"
	"sync"
	"testing"
	"time"
)

func TestCompletion(t *testing.T) {
	for _, c := range []struct {
		u, n int
		want *float64
	}{{0, 0, nil}, {0, 20, ptr(0)}, {5, 20, ptr(25)}, {1, 3, ptr(33.33)}, {20, 20, ptr(100)}} {
		got := completion(c.u, c.n)
		if (got == nil) != (c.want == nil) || (got != nil && *got != *c.want) {
			t.Errorf("completion(%d,%d) = %v, want %v", c.u, c.n, got, c.want)
		}
	}
}

func ptr(f float64) *float64 { return &f }

func achievementsServer(schema map[string]string, status map[string]int) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		app := r.URL.Query().Get("appid")
		if app == "" {
			app = r.URL.Query().Get("gameid")
		}
		if st := status[app]; st != 0 {
			w.WriteHeader(st)
			return
		}
		switch r.URL.Path {
		case "/ISteamUserStats/GetSchemaForGame/v2/":
			w.Write([]byte(schema[app]))
		case "/ISteamUserStats/GetPlayerAchievements/v1/":
			w.Write([]byte(`{"playerstats":{"achievements":[{"apiname":"A","achieved":1,"unlocktime":1700000000},{"apiname":"B","achieved":0,"unlocktime":0},{"apiname":"H","achieved":0,"unlocktime":0}]}}`))
		case "/ISteamUserStats/GetGlobalAchievementPercentagesForApp/v2/":
			w.Write([]byte(`{"achievementpercentages":{"achievements":[{"name":"A","percent":50.5},{"name":"B","percent":"12.25"}]}}`))
		default:
			w.WriteHeader(404)
		}
	}))
}

const schemaWith = `{"game":{"availableGameStats":{"achievements":[
 {"name":"A","displayName":"Alpha","description":"first","icon":"a.png","icongray":"a_gray.png","hidden":0},
 {"name":"B","displayName":"Beta","description":"second","icon":"b.png","icongray":"b_gray.png","hidden":0},
 {"name":"H","displayName":"Secret","description":"","icon":"h.png","icongray":"h_gray.png","hidden":1}]}}}`

func TestSteamAchievements(t *testing.T) {
	srv := achievementsServer(map[string]string{"10": schemaWith, "20": `{"game":{"gameName":"x"}}`}, map[string]int{"30": 500})
	defer srv.Close()
	s := steamAgainst(srv)
	got, err := s.achievements(context.Background(), "765", "10")
	if err != nil || len(got) != 3 {
		t.Fatalf("got %+v err %v", got, err)
	}
	at := time.Unix(1700000000, 0).UTC()
	a, b, h := got[0], got[1], got[2]
	if !a.unlocked || a.iconURL != "a.png" || a.rarityPercent != 50.5 || a.unlockedAt == nil || !a.unlockedAt.Equal(at) {
		t.Errorf("A: %+v", a)
	}
	if b.unlocked || b.iconURL != "b_gray.png" || b.rarityPercent != 12.25 || b.unlockedAt != nil {
		t.Errorf("B: %+v", b)
	}
	if !h.hidden || h.description != "" || h.rarityPercent != 0 {
		t.Errorf("H: %+v", h)
	}
	if none, err := s.achievements(context.Background(), "765", "20"); err != nil || len(none) != 0 {
		t.Errorf("sem conquistas: %v %v", none, err)
	}
	if _, err := s.achievements(context.Background(), "765", "30"); err == nil {
		t.Error("esperava erro HTTP")
	}
}

type fakeAchProvider struct{ failID string }

func (fakeAchProvider) games(context.Context, string) ([]game, error) { return nil, nil }
func (f fakeAchProvider) achievements(_ context.Context, _, id string) ([]achievement, error) {
	if id == f.failID {
		return nil, errors.New("boom")
	}
	return []achievement{{apiName: "A", unlocked: true}}, nil
}

type fakeAchStore struct {
	mu    sync.Mutex
	ids   []string
	saved []string
}

func (f *fakeAchStore) playedGameIDs(context.Context, string, string) ([]string, error) {
	return f.ids, nil
}
func (f *fakeAchStore) upsertAchievements(_ context.Context, _, _, id string, _ []achievement) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.saved = append(f.saved, id)
	return nil
}

func TestSyncAchievementsSkipsFailedGame(t *testing.T) {
	st := &fakeAchStore{ids: []string{"1", "2", "3"}}
	syncAchievements(context.Background(), fakeAchProvider{failID: "2"}, st, user{ID: "u", SteamID: "765"}, "steam", "765")
	sort.Strings(st.saved)
	if len(st.saved) != 2 || st.saved[0] != "1" || st.saved[1] != "3" {
		t.Fatalf("saved %v", st.saved)
	}
}

func TestSyncAchievementsNoGames(t *testing.T) {
	st := &fakeAchStore{}
	syncAchievements(context.Background(), fakeAchProvider{}, st, user{}, "steam", "")
	if len(st.saved) != 0 {
		t.Fatalf("saved %v", st.saved)
	}
}
