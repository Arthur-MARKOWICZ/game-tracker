package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const callbackPath = "/auth/steam/callback"

var (
	errInvalidAssertion = errors.New("steam did not confirm the login")
	claimedIDRe         = regexp.MustCompile(`^https://steamcommunity\.com/openid/id/(\d{17})$`)
)

type steamProfile struct {
	displayName       string
	avatarURL         string
	gameDetailsPublic bool
}

type steamClient interface {
	// verify confirma com a Steam os parâmetros openid.* do callback e devolve o SteamID.
	verify(ctx context.Context, q url.Values) (string, error)
	profile(ctx context.Context, steamID string) (steamProfile, error)
}

type httpSteam struct {
	apiKey, appURL string
	openidURL      string // https://steamcommunity.com/openid/login
	apiURL         string // https://api.steampowered.com
	http           *http.Client
}

func newHTTPSteam(apiKey, appURL string) *httpSteam {
	return &httpSteam{
		apiKey: apiKey, appURL: appURL,
		openidURL: "https://steamcommunity.com/openid/login",
		apiURL:    "https://api.steampowered.com",
		http:      &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *httpSteam) loginURL() string {
	q := url.Values{
		"openid.ns":         {"http://specs.openid.net/auth/2.0"},
		"openid.mode":       {"checkid_setup"},
		"openid.return_to":  {s.appURL + callbackPath},
		"openid.realm":      {s.appURL},
		"openid.identity":   {"http://specs.openid.net/auth/2.0/identifier_select"},
		"openid.claimed_id": {"http://specs.openid.net/auth/2.0/identifier_select"},
	}
	return s.openidURL + "?" + q.Encode()
}

func (s *httpSteam) verify(ctx context.Context, q url.Values) (string, error) {
	m := claimedIDRe.FindStringSubmatch(q.Get("openid.claimed_id"))
	signed := "," + q.Get("openid.signed") + ","
	if q.Get("openid.mode") != "id_res" || q.Get("openid.return_to") != s.appURL+callbackPath ||
		m == nil || q.Get("openid.identity") != q.Get("openid.claimed_id") ||
		!strings.Contains(signed, ",claimed_id,") || !strings.Contains(signed, ",return_to,") {
		return "", errInvalidAssertion
	}
	// Parâmetro repetido deixa q.Get e a Steam lerem valores diferentes.
	form := url.Values{}
	for k, v := range q {
		if strings.HasPrefix(k, "openid.") {
			if len(v) != 1 {
				return "", errInvalidAssertion
			}
			form[k] = v
		}
	}
	form.Set("openid.mode", "check_authentication")
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, s.openidURL, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := s.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("steam openid: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("steam openid: HTTP %d", resp.StatusCode)
	}
	if !strings.Contains(string(body), "is_valid:true") {
		return "", errInvalidAssertion
	}
	return m[1], nil
}

func (s *httpSteam) profile(ctx context.Context, steamID string) (steamProfile, error) {
	var sum struct {
		Response struct {
			Players []struct {
				PersonaName string `json:"personaname"`
				AvatarFull  string `json:"avatarfull"`
			} `json:"players"`
		} `json:"response"`
	}
	if err := s.getJSON(ctx, "/ISteamUser/GetPlayerSummaries/v2/", url.Values{"steamids": {steamID}}, &sum); err != nil {
		return steamProfile{}, err
	}
	if len(sum.Response.Players) == 0 {
		return steamProfile{}, errors.New("steam api: player not found")
	}
	// Sem a chave "games" a Steam não expõe a biblioteca: "Detalhes do jogo" privado.
	var owned struct {
		Response struct {
			Games []json.RawMessage `json:"games"`
		} `json:"response"`
	}
	if err := s.getJSON(ctx, "/IPlayerService/GetOwnedGames/v1/", url.Values{"steamid": {steamID}}, &owned); err != nil {
		return steamProfile{}, err
	}
	p := sum.Response.Players[0]
	return steamProfile{displayName: p.PersonaName, avatarURL: p.AvatarFull, gameDetailsPublic: owned.Response.Games != nil}, nil
}

func (s *httpSteam) getJSON(ctx context.Context, path string, q url.Values, out any) error {
	q.Set("key", s.apiKey)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, s.apiURL+path+"?"+q.Encode(), nil)
	resp, err := s.http.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err // *url.Error carrega a URL, e ela contém a chave
		}
		return fmt.Errorf("steam api: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("steam api: HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(out)
}

// game é o modelo comum de um jogo, independente da plataforma.
type game struct {
	externalID, name, imageURL             string
	playtimeMinutes, playtime2WeeksMinutes int
}

// achievement é uma conquista de um jogo, já unida ao progresso do usuário e à raridade global.
type achievement struct {
	apiName, name, description, iconURL string
	hidden, unlocked                    bool
	unlockedAt                          *time.Time
	rarityPercent                       float64
}

// provider é o contrato mínimo de uma plataforma; a issue 4 acrescenta tempo.
type provider interface {
	games(ctx context.Context, externalUserID string) ([]game, error)
	// achievements devolve lista vazia, sem erro, para jogo sem conquistas.
	achievements(ctx context.Context, externalUserID, externalGameID string) ([]achievement, error)
}

// completion é o percentual de conquistas desbloqueadas; nil quando o jogo não tem conquistas.
func completion(unlocked, total int) *float64 {
	if total == 0 {
		return nil
	}
	p := math.Round(float64(unlocked)/float64(total)*10000) / 100
	return &p
}

func (s *httpSteam) achievements(ctx context.Context, steamID, appID string) ([]achievement, error) {
	// O esquema vem primeiro: GetPlayerAchievements responde 400 para jogo sem conquistas.
	var schema struct {
		Game struct {
			Stats struct {
				Achievements []struct {
					Name, DisplayName, Description, Icon, IconGray string
					Hidden                                         int
				} `json:"achievements"`
			} `json:"availableGameStats"`
		} `json:"game"`
	}
	if err := s.getJSON(ctx, "/ISteamUserStats/GetSchemaForGame/v2/", url.Values{"appid": {appID}, "l": {"english"}}, &schema); err != nil {
		return nil, err
	}
	def := schema.Game.Stats.Achievements
	if len(def) == 0 {
		return nil, nil
	}
	var mine struct {
		PlayerStats struct {
			Achievements []struct {
				APIName    string `json:"apiname"`
				Achieved   int    `json:"achieved"`
				UnlockTime int64  `json:"unlocktime"`
			} `json:"achievements"`
		} `json:"playerstats"`
	}
	if err := s.getJSON(ctx, "/ISteamUserStats/GetPlayerAchievements/v1/", url.Values{"steamid": {steamID}, "appid": {appID}}, &mine); err != nil {
		return nil, err
	}
	var global struct {
		AP struct {
			Achievements []struct {
				Name    string      `json:"name"`
				Percent json.Number `json:"percent"` // número ou string, conforme a versão da API
			} `json:"achievements"`
		} `json:"achievementpercentages"`
	}
	if err := s.getJSON(ctx, "/ISteamUserStats/GetGlobalAchievementPercentagesForApp/v2/", url.Values{"gameid": {appID}}, &global); err != nil {
		return nil, err
	}
	rarity := map[string]float64{}
	for _, g := range global.AP.Achievements {
		if f, err := g.Percent.Float64(); err == nil {
			rarity[g.Name] = f
		}
	}
	done := map[string]int64{}
	for _, m := range mine.PlayerStats.Achievements {
		if m.Achieved == 1 {
			done[m.APIName] = m.UnlockTime
		}
	}
	out := make([]achievement, 0, len(def))
	for _, d := range def {
		a := achievement{apiName: d.Name, name: d.DisplayName, description: d.Description, iconURL: d.IconGray, hidden: d.Hidden == 1, rarityPercent: rarity[d.Name]}
		if at, ok := done[d.Name]; ok {
			a.unlocked, a.iconURL = true, d.Icon
			if at > 0 {
				t := time.Unix(at, 0).UTC()
				a.unlockedAt = &t
			}
		}
		out = append(out, a)
	}
	return out, nil
}

// games devolve lista vazia, sem erro, quando "Detalhes do jogo" é privado.
func (s *httpSteam) games(ctx context.Context, steamID string) ([]game, error) {
	var owned struct {
		Response struct {
			Games []struct {
				AppID           int    `json:"appid"`
				Name            string `json:"name"`
				PlaytimeForever int    `json:"playtime_forever"`
			} `json:"games"`
		} `json:"response"`
	}
	if err := s.getJSON(ctx, "/IPlayerService/GetOwnedGames/v1/", url.Values{"steamid": {steamID}, "include_appinfo": {"1"}}, &owned); err != nil {
		return nil, err
	}
	if len(owned.Response.Games) == 0 {
		return nil, nil
	}
	var recent struct {
		Response struct {
			Games []struct {
				AppID         int `json:"appid"`
				Playtime2Week int `json:"playtime_2weeks"`
			} `json:"games"`
		} `json:"response"`
	}
	if err := s.getJSON(ctx, "/IPlayerService/GetRecentlyPlayedGames/v1/", url.Values{"steamid": {steamID}}, &recent); err != nil {
		return nil, err
	}
	twoWeeks := map[int]int{}
	for _, g := range recent.Response.Games {
		twoWeeks[g.AppID] = g.Playtime2Week
	}
	out := make([]game, 0, len(owned.Response.Games))
	for _, g := range owned.Response.Games {
		id := strconv.Itoa(g.AppID)
		if g.Name == "" {
			g.Name = "App " + id // apps removidos da loja vêm sem nome
		}
		out = append(out, game{
			externalID: id, name: g.Name, playtimeMinutes: g.PlaytimeForever, playtime2WeeksMinutes: twoWeeks[g.AppID],
			imageURL: "https://cdn.cloudflare.steamstatic.com/steam/apps/" + id + "/header.jpg",
		})
	}
	return out, nil
}
