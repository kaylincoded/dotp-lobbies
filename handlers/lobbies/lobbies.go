package lobbies

import (
	"context"
	"errors"
	"log"
	"slices"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/characters"
	"app/services"
	"app/steam"
	"app/trailerpark"
)

type Filters struct {
	Rules string `json:"rules"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"rules":     filters.Rules,
		"rulesList": rulesOptions(),
	}

	raw, err := services.From(r).Steam.Lobbies(r)
	if err != nil {
		props["error"] = steamProblem(err)
		props["lobbies"] = []trailerpark.Lobby{}

		return inertia.Render("Lobbies/Index", props)
	}

	selected, filtered := trailerpark.ParseHouseRules(filters.Rules)
	lobbies := make([]trailerpark.Lobby, 0, len(raw))
	for _, item := range raw {
		lobby := trailerpark.Decode(item)
		if filtered && lobby.HouseRules != selected {
			continue
		}
		lobbies = append(lobbies, lobby)
	}

	addCharacters(r, lobbies)
	props["lobbies"] = lobbies

	return inertia.Render("Lobbies/Index", props)
}

type rulesOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

func rulesOptions() []rulesOption {
	options := []rulesOption{{Value: "", Label: "All House Rules"}}
	for _, rules := range trailerpark.HouseRulesOrder {
		options = append(options, rulesOption{Value: string(rules), Label: trailerpark.HouseRulesName(rules)})
	}

	return options
}

type problem struct {
	Title  string `json:"title"`
	Hint   string `json:"hint"`
	Detail string `json:"detail"`
}

func steamProblem(err error) problem {
	var known *steam.Error
	if errors.As(err, &known) {
		return problem{Title: known.Problem.Title(), Hint: known.Problem.Hint(), Detail: known.Err.Error()}
	}

	return problem{Title: "Couldn't reach Steam", Hint: steam.SteamUnavailable.Hint(), Detail: err.Error()}
}

// addCharacters adds in-game names to the lobby you're in. They're a nicety, so
// a game that isn't running or was updated just leaves them out.
func addCharacters(r *web.Request, lobbies []trailerpark.Lobby) {
	source := services.From(r).Characters
	joined := slices.IndexFunc(lobbies, func(l trailerpark.Lobby) bool { return l.Joined })
	if source == nil || joined < 0 {
		return
	}

	ctx, cancel := context.WithTimeout(r, 10*time.Second)
	defer cancel()

	players, err := source.Players(ctx)
	if err != nil {
		if !errors.Is(err, characters.ErrNotRunning) {
			log.Printf("reading character names: %v", err)
		}
		return
	}

	lobbies[joined].AddCharacters(players)
}
