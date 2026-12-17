package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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

// provider é o contrato mínimo de uma plataforma; a issue 4 acrescenta conquistas e tempo.
type provider interface {
	games(ctx context.Context, externalUserID string) ([]game, error)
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
