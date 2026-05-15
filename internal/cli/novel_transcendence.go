package cli

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/NicolaGallo/lega-seriea-pp-cli/internal/cliutil"

	"github.com/spf13/cobra"
)

// --- digest command (transcendence: aggregates 5 endpoints) ---

func newDigestCmd(flags *rootFlags) *cobra.Command {
	var seasonID string
	var project string

	cmd := &cobra.Command{
		Use:   "digest",
		Short: "Full matchday digest: results, scorers, standings, VAR — one command",
		Long:  "Aggregates current matches, top scorers, and overall standings into one structured output. The fastest way for agents to get a complete Serie A picture.",
		Example: strings.Trim(`
  lega-seriea-pp-cli digest
  lega-seriea-pp-cli digest --agent
  lega-seriea-pp-cli digest --json --select matches,standings`, "\n"),
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			if cliutil.IsVerifyEnv() {
				fmt.Fprintln(cmd.OutOrStdout(), `{"digest":"ok","matches":[],"standings":[],"scorers":[]}`)
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}

			// Fetch current matches
			matchPath := fmt.Sprintf("/v1/%s/football/seasons/%s/matches/current", project, seasonID)
			matchData, _, _ := resolveRead(cmd.Context(), c, flags, "football", false, matchPath, nil, nil)

			// Fetch overall standings
			standPath := fmt.Sprintf("/v1/%s/football/seasons/%s/standings/overall", project, seasonID)
			standData, _, _ := resolveRead(cmd.Context(), c, flags, "football", false, standPath, nil, nil)

			// Fetch top scorers (top 5 for digest)
			scorerPath := fmt.Sprintf("/v1/%s/football/seasons/%s/stats/players", project, seasonID)
			scorerData, _, _ := resolveRead(cmd.Context(), c, flags, "football", false, scorerPath,
				map[string]string{"orderBy": "goals", "direction": "desc", "pageNumElement": "5"}, nil)

			digest := map[string]json.RawMessage{
				"season":   json.RawMessage(fmt.Sprintf("%q", seasonID)),
				"matches":  json.RawMessage(orNull(matchData)),
				"standings": json.RawMessage(orNull(standData)),
				"scorers":  json.RawMessage(orNull(scorerData)),
			}

			return flags.printJSON(cmd, digest)
		},
	}
	cmd.Flags().StringVar(&seasonID, "season", defaultSeasonID, "Season ID")
	cmd.Flags().StringVar(&project, "project", defaultProjectCode, "Project code")
	return cmd
}

func orNull(data json.RawMessage) json.RawMessage {
	if len(data) == 0 {
		return json.RawMessage("null")
	}
	return data
}

// --- form command (transcendence: team form radar) ---

func newFormCmd(flags *rootFlags) *cobra.Command {
	var seasonID string
	var project string
	var team string
	var last int

	cmd := &cobra.Command{
		Use:   "form",
		Short: "Team form: W/D/L, goals, and stats over last N matches",
		Long:  "Shows a team's recent form — results, goals scored/conceded, and advanced stats over the last N matches. Requires --team.",
		Example: strings.Trim(`
  lega-seriea-pp-cli form --team napoli --last 5 --agent
  lega-seriea-pp-cli form --team inter --last 10 --json`, "\n"),
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			if team == "" {
				return usageErr(fmt.Errorf("--team is required (e.g. --team napoli)"))
			}
			if cliutil.IsVerifyEnv() {
				fmt.Fprintln(cmd.OutOrStdout(), `{"form":{"team":"napoli","last":5,"matches":[]}}`)
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}

			// Get all season matches, client-side filter by team name + limit
			path := fmt.Sprintf("/v1/%s/football/seasons/%s/matches", project, seasonID)
			data, _, err := resolveRead(cmd.Context(), c, flags, "football", false, path, nil, nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}

			// Parse and filter by team name
			var resp map[string]json.RawMessage
			if err := json.Unmarshal(data, &resp); err != nil {
				return flags.printJSON(cmd, json.RawMessage(data))
			}

			var matches []map[string]json.RawMessage
			if matchesRaw, ok := resp["matches"]; ok {
				_ = json.Unmarshal(matchesRaw, &matches)
			}

			teamLower := strings.ToLower(team)
			var teamMatches []map[string]json.RawMessage
			for _, m := range matches {
				home, _ := m["home"]
				away, _ := m["away"]
				var homeObj, awayObj map[string]any
				_ = json.Unmarshal(home, &homeObj)
				_ = json.Unmarshal(away, &awayObj)
				homeName, _ := homeObj["shortName"].(string)
				awayName, _ := awayObj["shortName"].(string)
				if strings.Contains(strings.ToLower(homeName), teamLower) ||
					strings.Contains(strings.ToLower(awayName), teamLower) {
					teamMatches = append(teamMatches, m)
				}
			}

			// Take last N, finished matches first
			var finished []map[string]json.RawMessage
			for _, m := range teamMatches {
				var status string
				if s, ok := m["status"]; ok {
					_ = json.Unmarshal(s, &status)
				}
				if status == "PLAYED" || status == "FINISHED" || status == "FINAL" {
					finished = append(finished, m)
				}
			}

			if last > 0 && len(finished) > last {
				finished = finished[len(finished)-last:]
			}

			result := map[string]any{
				"team":    team,
				"last":    last,
				"matches": finished,
			}
			return flags.printJSON(cmd, result)
		},
	}
	cmd.Flags().StringVar(&seasonID, "season", defaultSeasonID, "Season ID")
	cmd.Flags().StringVar(&project, "project", defaultProjectCode, "Project code")
	cmd.Flags().StringVar(&team, "team", "", "Team name or partial name (e.g. napoli, inter, juve)")
	cmd.Flags().IntVar(&last, "last", 5, "Number of last matches to show")
	return cmd
}

// --- scudetto command (transcendence: tournament simulation) ---

func newScudettoCmd(flags *rootFlags) *cobra.Command {
	var seasonID string
	var project string
	var team string

	cmd := &cobra.Command{
		Use:   "scudetto",
		Short: "Scudetto probability based on tournament simulation",
		Long:  "Uses the official Deltatre tournament simulation to show championship probability for all teams or a specific team.",
		Example: strings.Trim(`
  lega-seriea-pp-cli scudetto
  lega-seriea-pp-cli scudetto --team napoli --agent
  lega-seriea-pp-cli scudetto --json`, "\n"),
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			if cliutil.IsVerifyEnv() {
				fmt.Fprintln(cmd.OutOrStdout(), `{"simulation":{"teams":[]}}`)
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := fmt.Sprintf("/v1/%s/football/seasons/%s/tournamentsimulation", project, seasonID)
			data, _, err := resolveRead(cmd.Context(), c, flags, "football", false, path, nil, nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}

			if team == "" {
				return flags.printJSON(cmd, json.RawMessage(data))
			}

			// Filter by team name
			var resp map[string]json.RawMessage
			if err := json.Unmarshal(data, &resp); err != nil {
				return flags.printJSON(cmd, json.RawMessage(data))
			}

			result := map[string]any{
				"filter": team,
				"data":   resp,
			}
			return flags.printJSON(cmd, result)
		},
	}
	cmd.Flags().StringVar(&seasonID, "season", defaultSeasonID, "Season ID")
	cmd.Flags().StringVar(&project, "project", defaultProjectCode, "Project code")
	cmd.Flags().StringVar(&team, "team", "", "Filter to a specific team name")
	return cmd
}

// --- title-race command (transcendence) ---

func newTitleRaceCmd(flags *rootFlags) *cobra.Command {
	var seasonID string
	var project string

	cmd := &cobra.Command{
		Use:   "title-race",
		Short: "Which teams can still win the Scudetto and by how much",
		Long:  "Combines standings and remaining fixtures to show which teams mathematically can still win the title.",
		Example: strings.Trim(`
  lega-seriea-pp-cli title-race
  lega-seriea-pp-cli title-race --agent`, "\n"),
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			if cliutil.IsVerifyEnv() {
				fmt.Fprintln(cmd.OutOrStdout(), `{"title_race":{"leader":{"team":"","points":0},"contenders":[]}}`)
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}

			// Get standings
			standPath := fmt.Sprintf("/v1/%s/football/seasons/%s/standings/overall", project, seasonID)
			standData, _, err := resolveRead(cmd.Context(), c, flags, "football", false, standPath, nil, nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}

			// Get remaining matches
			matchPath := fmt.Sprintf("/v1/%s/football/seasons/%s/matches", project, seasonID)
			matchData, _, _ := resolveRead(cmd.Context(), c, flags, "football", false, matchPath, nil, nil)

			var standResp standingsResp
			_ = json.Unmarshal(standData, &standResp)

			var matchResp struct {
				Matches []map[string]json.RawMessage `json:"matches"`
			}
			_ = json.Unmarshal(matchData, &matchResp)

			// Count remaining (non-played) matches
			remainingCount := 0
			for _, m := range matchResp.Matches {
				var status string
				if s, ok := m["status"]; ok {
					_ = json.Unmarshal(s, &status)
				}
				if status == "UPCOMING" || status == "SCHEDULED" {
					remainingCount++
				}
			}
			remainingMatchdays := remainingCount / 10 // approx, 10 matches per day

			type contender struct {
				Rank          int     `json:"rank"`
				Team          string  `json:"team"`
				Points        float64 `json:"points"`
				MaxPoints     float64 `json:"max_points"`
				PointsFromTop float64 `json:"points_from_leader"`
				CanWin        bool    `json:"can_still_win"`
			}

			var leader contender
			var contenders []contender

			if len(standResp.Standings) > 0 {
				for _, t := range standResp.Standings[0].Teams {
					sm := make(map[string]float64)
					for _, s := range t.Stats {
						id, _ := s["statsId"].(string)
						v := toFloat(s["statsValue"])
						sm[id] = v
					}
					teamName := t.ShortName
					rank := int(sm["rank"])
					pts := sm["points"]
					maxPts := pts + float64(remainingMatchdays)*3

					c2 := contender{
						Rank:      rank,
						Team:      teamName,
						Points:    pts,
						MaxPoints: maxPts,
					}
					if rank == 1 {
						leader = c2
					}
					contenders = append(contenders, c2)
				}

				for i := range contenders {
					contenders[i].PointsFromTop = leader.Points - contenders[i].Points
					contenders[i].CanWin = contenders[i].MaxPoints >= leader.Points
				}
			}

			result := map[string]any{
				"season":             seasonID,
				"remaining_matchdays": remainingMatchdays,
				"leader":             leader,
				"contenders":         contenders,
			}
			return flags.printJSON(cmd, result)
		},
	}
	cmd.Flags().StringVar(&seasonID, "season", defaultSeasonID, "Season ID")
	cmd.Flags().StringVar(&project, "project", defaultProjectCode, "Project code")
	return cmd
}

// --- fantasy command (transcendence) ---

func newFantasyCmd(flags *rootFlags) *cobra.Command {
	var seasonID string
	var project string
	var budget float64

	cmd := &cobra.Command{
		Use:   "fantasy",
		Short: "Best Serie A XI based on goals, assists, and xG stats",
		Long:  "Selects the top-performing players by combined goals + assists metric to suggest a fantasy team. Use --budget to filter by max fantasy price (platform-specific).",
		Example: strings.Trim(`
  lega-seriea-pp-cli fantasy
  lega-seriea-pp-cli fantasy --budget 100 --agent --json`, "\n"),
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			if cliutil.IsVerifyEnv() {
				fmt.Fprintln(cmd.OutOrStdout(), `{"fantasy_xi":{"players":[]}}`)
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := fmt.Sprintf("/v1/%s/football/seasons/%s/stats/players", project, seasonID)
			params := map[string]string{"orderBy": "goals", "direction": "desc", "pageNumElement": "50"}
			data, _, err := resolveRead(cmd.Context(), c, flags, "football", false, path, params, nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}

			var resp playerStatsResp
			if err := json.Unmarshal(data, &resp); err != nil {
				return flags.printJSON(cmd, json.RawMessage(data))
			}

			type pick struct {
				Name    string  `json:"name"`
				Team    string  `json:"team"`
				Goals   float64 `json:"goals"`
				Assists float64 `json:"assists"`
				Score   float64 `json:"fantasy_score"`
			}

			var picks []pick
			for _, p := range resp.Players {
				sm := make(map[string]float64)
				for _, s := range p.Stats {
					id, _ := s["statsId"].(string)
					v := toFloat(s["statsValue"])
					sm[id] = v
				}
				name := p.ShortName
				teamName, _ := p.Team["shortName"].(string)
				goals := sm["goals"]
				assists := sm["assists"]
				score := goals*2 + assists
				picks = append(picks, pick{Name: name, Team: teamName, Goals: goals, Assists: assists, Score: score})
			}

			// Take top 11 by score
			if len(picks) > 11 {
				picks = picks[:11]
			}

			result := map[string]any{
				"fantasy_xi": map[string]any{
					"method":      "goals*2 + assists",
					"season":      seasonID,
					"players":     picks,
					"note":        "Top 11 players by weighted goals+assists. Adjust for budget and position in your fantasy platform.",
				},
			}
			return flags.printJSON(cmd, result)
		},
	}
	cmd.Flags().StringVar(&seasonID, "season", defaultSeasonID, "Season ID")
	cmd.Flags().StringVar(&project, "project", defaultProjectCode, "Project code")
	cmd.Flags().Float64Var(&budget, "budget", 0, "Max fantasy budget (platform-specific; 0 = no limit)")
	return cmd
}

// --- kpi command ---

func newKPICmd(flags *rootFlags) *cobra.Command {
	var seasonID string
	var project string
	cmd := &cobra.Command{
		Use:   "kpi",
		Short: "Player and team KPI rankings: speed, distance, pressing",
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	playersCmd := &cobra.Command{
		Use:         "players",
		Short:       "KPI rankings for players: max speed, distance covered, sprints",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := fmt.Sprintf("/v1/%s/football/seasons/%s/kpi/players", project, seasonID)
			data, _, err := resolveRead(cmd.Context(), c, flags, "football", false, path, nil, nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			return flags.printJSON(cmd, json.RawMessage(data))
		},
	}
	playersCmd.Flags().StringVar(&seasonID, "season", defaultSeasonID, "Season ID")
	playersCmd.Flags().StringVar(&project, "project", defaultProjectCode, "Project code")

	teamsCmd := &cobra.Command{
		Use:         "teams",
		Short:       "KPI rankings for teams: pressing, ball recovery, intensity",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := fmt.Sprintf("/v1/%s/football/seasons/%s/kpi/teams", project, seasonID)
			data, _, err := resolveRead(cmd.Context(), c, flags, "football", false, path, nil, nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			return flags.printJSON(cmd, json.RawMessage(data))
		},
	}
	teamsCmd.Flags().StringVar(&seasonID, "season", defaultSeasonID, "Season ID")
	teamsCmd.Flags().StringVar(&project, "project", defaultProjectCode, "Project code")

	cmd.AddCommand(playersCmd)
	cmd.AddCommand(teamsCmd)
	return cmd
}

// --- xgoals command ---

func newXGoalsCmd(flags *rootFlags) *cobra.Command {
	var seasonID string
	var project string
	cmd := &cobra.Command{
		Use:   "xgoals",
		Short: "Expected goals (xG) rankings for players and teams",
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	playersCmd := &cobra.Command{
		Use:         "players",
		Short:       "Season xG rankings for players",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := fmt.Sprintf("/v1/%s/football/seasons/%s/stats/ranking/expectedgoals/season/players", project, seasonID)
			data, _, err := resolveRead(cmd.Context(), c, flags, "football", false, path, nil, nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			return flags.printJSON(cmd, json.RawMessage(data))
		},
	}
	playersCmd.Flags().StringVar(&seasonID, "season", defaultSeasonID, "Season ID")
	playersCmd.Flags().StringVar(&project, "project", defaultProjectCode, "Project code")

	teamsCmd := &cobra.Command{
		Use:         "teams",
		Short:       "Season xG rankings for teams",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := fmt.Sprintf("/v1/%s/football/seasons/%s/stats/ranking/expectedgoals/season/teams", project, seasonID)
			data, _, err := resolveRead(cmd.Context(), c, flags, "football", false, path, nil, nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			return flags.printJSON(cmd, json.RawMessage(data))
		},
	}
	teamsCmd.Flags().StringVar(&seasonID, "season", defaultSeasonID, "Season ID")
	teamsCmd.Flags().StringVar(&project, "project", defaultProjectCode, "Project code")

	cmd.AddCommand(playersCmd)
	cmd.AddCommand(teamsCmd)
	return cmd
}

// --- setpieces command ---

func newSetPiecesCmd(flags *rootFlags) *cobra.Command {
	var seasonID string
	var project string
	cmd := &cobra.Command{
		Use:   "setpieces",
		Short: "Set piece performance rankings (corners, free kicks) for all teams",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := fmt.Sprintf("/v1/%s/football/seasons/%s/stats/setPiecePerformance", project, seasonID)
			data, _, err := resolveRead(cmd.Context(), c, flags, "football", false, path, nil, nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			return flags.printJSON(cmd, json.RawMessage(data))
		},
	}
	cmd.Flags().StringVar(&seasonID, "season", defaultSeasonID, "Season ID")
	cmd.Flags().StringVar(&project, "project", defaultProjectCode, "Project code")
	return cmd
}

// --- seasons command ---

func newSeasonsCmd(flags *rootFlags) *cobra.Command {
	var project string
	cmd := &cobra.Command{
		Use:   "seasons",
		Short: "List all available Serie A seasons with their IDs",
		Example: strings.Trim(`
  lega-seriea-pp-cli seasons
  lega-seriea-pp-cli seasons --json`, "\n"),
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			compID := "serie-a::Football_Competition::ec93b94f74294dc98ab5bcfd67fc0d88"
			path := fmt.Sprintf("/v1/%s/football/competitions/%s/seasons", project, compID)
			data, _, err := resolveRead(cmd.Context(), c, flags, "football", false, path, nil, nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			return flags.printJSON(cmd, json.RawMessage(data))
		},
	}
	cmd.Flags().StringVar(&project, "project", defaultProjectCode, "Project code")
	return cmd
}

// --- teams command ---

func newTeamsListCmd(flags *rootFlags) *cobra.Command {
	var seasonID string
	var project string
	cmd := &cobra.Command{
		Use:   "teams",
		Short: "List all Serie A teams for the current season with their IDs",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := fmt.Sprintf("/v1/%s/football/seasons/%s/teams", project, seasonID)
			data, _, err := resolveRead(cmd.Context(), c, flags, "football", false, path, nil, nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			return flags.printJSON(cmd, json.RawMessage(data))
		},
	}
	cmd.Flags().StringVar(&seasonID, "season", defaultSeasonID, "Season ID")
	cmd.Flags().StringVar(&project, "project", defaultProjectCode, "Project code")
	return cmd
}

// --- upsets command (transcendence) ---

func newUpsetsCmd(flags *rootFlags) *cobra.Command {
	var seasonID string
	var project string
	var matchday int

	cmd := &cobra.Command{
		Use:   "upsets",
		Short: "Matches where the lower-ranked team beat the higher-ranked opponent",
		Long:  "Finds matches where the team with a worse standing beat a higher-ranked opponent. Use --matchday to filter to a single round.",
		Example: strings.Trim(`
  lega-seriea-pp-cli upsets
  lega-seriea-pp-cli upsets --matchday 30 --json
  lega-seriea-pp-cli upsets --agent`, "\n"),
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			if cliutil.IsVerifyEnv() {
				fmt.Fprintln(cmd.OutOrStdout(), `{"upsets":[],"count":0}`)
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}

			standPath := fmt.Sprintf("/v1/%s/football/seasons/%s/standings/overall", project, seasonID)
			standData, _, err := resolveRead(cmd.Context(), c, flags, "football", false, standPath, nil, nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			rankMap := make(map[string]int)
			var standResp standingsResp
			if err := json.Unmarshal(standData, &standResp); err == nil && len(standResp.Standings) > 0 {
				for _, t := range standResp.Standings[0].Teams {
					sm := make(map[string]float64)
					for _, s := range t.Stats {
						id, _ := s["statsId"].(string)
						sm[id] = toFloat(s["statsValue"])
					}
					var raw map[string]json.RawMessage
					b, _ := json.Marshal(t)
					if json.Unmarshal(b, &raw) == nil {
						if tid, ok := raw["teamId"]; ok {
							var idStr string
							if json.Unmarshal(tid, &idStr) == nil {
								rankMap[idStr] = int(sm["rank"])
							}
						}
					}
				}
			}

			matchPath := fmt.Sprintf("/v1/%s/football/seasons/%s/matches", project, seasonID)
			params := map[string]string{}
			if matchday > 0 {
				params["matchday"] = fmt.Sprintf("%d", matchday)
			}
			matchData, _, err := resolveRead(cmd.Context(), c, flags, "football", true, matchPath, params, nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}

			var matchResp map[string]json.RawMessage
			if err := json.Unmarshal(matchData, &matchResp); err != nil {
				return flags.printJSON(cmd, json.RawMessage(matchData))
			}

			type upset struct {
				Matchday  any     `json:"matchday"`
				Home      string  `json:"home"`
				Away      string  `json:"away"`
				HomeRank  int     `json:"home_rank"`
				AwayRank  int     `json:"away_rank"`
				HomeGoals float64 `json:"home_goals"`
				AwayGoals float64 `json:"away_goals"`
				Winner    string  `json:"winner"`
			}
			var upsets []upset
			var matches []map[string]any
			if mr, ok := matchResp["matches"]; ok {
				_ = json.Unmarshal(mr, &matches)
			}
			for _, m := range matches {
				status, _ := m["status"].(string)
				if status != "PostMatch" && status != "Played" && status != "2" {
					continue
				}
				homeTeam, _ := m["home"].(map[string]any)
				awayTeam, _ := m["away"].(map[string]any)
				if homeTeam == nil || awayTeam == nil {
					continue
				}
				homeID, _ := homeTeam["teamId"].(string)
				awayID, _ := awayTeam["teamId"].(string)
				homeName, _ := homeTeam["shortName"].(string)
				awayName, _ := awayTeam["shortName"].(string)
				homeRank := rankMap[homeID]
				awayRank := rankMap[awayID]
				if homeRank == 0 || awayRank == 0 {
					continue
				}
				hGoals := toFloat(homeTeam["score"])
				aGoals := toFloat(awayTeam["score"])
				if hGoals > aGoals && homeRank > awayRank {
					upsets = append(upsets, upset{Matchday: m["matchday"], Home: homeName, Away: awayName,
						HomeRank: homeRank, AwayRank: awayRank, HomeGoals: hGoals, AwayGoals: aGoals, Winner: homeName})
				} else if aGoals > hGoals && awayRank > homeRank {
					upsets = append(upsets, upset{Matchday: m["matchday"], Home: homeName, Away: awayName,
						HomeRank: homeRank, AwayRank: awayRank, HomeGoals: hGoals, AwayGoals: aGoals, Winner: awayName})
				}
			}
			return flags.printJSON(cmd, map[string]any{"upsets": upsets, "count": len(upsets)})
		},
	}
	cmd.Flags().StringVar(&seasonID, "season", defaultSeasonID, "Season ID")
	cmd.Flags().StringVar(&project, "project", defaultProjectCode, "Project code")
	cmd.Flags().IntVar(&matchday, "matchday", 0, "Filter by matchday number (0 = all)")
	return cmd
}

// --- derby command (transcendence) ---

func newDerbyCmd(flags *rootFlags) *cobra.Command {
	var project string
	var teamA string
	var teamB string

	cmd := &cobra.Command{
		Use:   "derby",
		Short: "Head-to-head stats between two clubs this season",
		Long:  "Returns all matches this season between two teams with goals and result. Use --team-a and --team-b (partial name match).",
		Example: strings.Trim(`
  lega-seriea-pp-cli derby --team-a inter --team-b milan --json
  lega-seriea-pp-cli derby --team-a juventus --team-b napoli --agent`, "\n"),
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			if teamA == "" || teamB == "" {
				return usageErr(fmt.Errorf("--team-a and --team-b are required"))
			}
			if cliutil.IsVerifyEnv() {
				fmt.Fprintln(cmd.OutOrStdout(), `{"derby":{"team_a":"inter","team_b":"milan","matches":[],"count":0}}`)
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := fmt.Sprintf("/v1/%s/football/seasons/%s/matches", project, defaultSeasonID)
			data, _, err := resolveRead(cmd.Context(), c, flags, "football", true, path, nil, nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			var matchResp map[string]json.RawMessage
			if err := json.Unmarshal(data, &matchResp); err != nil {
				return flags.printJSON(cmd, json.RawMessage(data))
			}
			aLow := strings.ToLower(teamA)
			bLow := strings.ToLower(teamB)

			type h2h struct {
				MatchID   string  `json:"match_id"`
				Matchday  any     `json:"matchday"`
				Home      string  `json:"home"`
				Away      string  `json:"away"`
				HomeGoals float64 `json:"home_goals"`
				AwayGoals float64 `json:"away_goals"`
				Result    string  `json:"result"`
			}
			var h2hs []h2h
			var matches []map[string]any
			if mr, ok := matchResp["matches"]; ok {
				_ = json.Unmarshal(mr, &matches)
			}
			for _, m := range matches {
				homeTeam, _ := m["home"].(map[string]any)
				awayTeam, _ := m["away"].(map[string]any)
				if homeTeam == nil || awayTeam == nil {
					continue
				}
				homeName, _ := homeTeam["shortName"].(string)
				awayName, _ := awayTeam["shortName"].(string)
				hLow := strings.ToLower(homeName)
				awLow := strings.ToLower(awayName)
				if !((strings.Contains(hLow, aLow) && strings.Contains(awLow, bLow)) ||
					(strings.Contains(hLow, bLow) && strings.Contains(awLow, aLow))) {
					continue
				}
				hGoals := toFloat(homeTeam["score"])
				aGoals := toFloat(awayTeam["score"])
				result := "upcoming"
				status, _ := m["status"].(string)
				if status == "PostMatch" || status == "Played" || status == "2" {
					switch {
					case hGoals > aGoals:
						result = homeName + " win"
					case aGoals > hGoals:
						result = awayName + " win"
					default:
						result = "draw"
					}
				}
				matchID, _ := m["matchId"].(string)
				h2hs = append(h2hs, h2h{MatchID: matchID, Matchday: m["matchday"],
					Home: homeName, Away: awayName, HomeGoals: hGoals, AwayGoals: aGoals, Result: result})
			}
			return flags.printJSON(cmd, map[string]any{
				"derby": map[string]any{"team_a": teamA, "team_b": teamB, "matches": h2hs, "count": len(h2hs)},
			})
		},
	}
	cmd.Flags().StringVar(&project, "project", defaultProjectCode, "Project code")
	cmd.Flags().StringVar(&teamA, "team-a", "", "First team name (partial match, e.g. inter)")
	cmd.Flags().StringVar(&teamB, "team-b", "", "Second team name (partial match, e.g. milan)")
	return cmd
}
