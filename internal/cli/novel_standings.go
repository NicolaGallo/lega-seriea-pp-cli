package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

// Default season and project for Serie A queries.
const defaultProjectCode = "serie-a"
const defaultSeasonID = "serie-a::Football_Season::5f0e080fc3a44073984b75b3a8e06a8a"

// --- standings command ---

func newStandingsCmd(flags *rootFlags) *cobra.Command {
	var seasonID string
	var project string

	cmd := &cobra.Command{
		Use:   "standings",
		Short: "Current Serie A classifica with points, W/D/L, GF/GA/GD",
		Long:  "Show the current Serie A standings table. Data sourced from the official Deltatre SDP.",
		Example: strings.Trim(`
  lega-seriea-pp-cli standings
  lega-seriea-pp-cli standings --json
  lega-seriea-pp-cli standings --season serie-a::Football_Season::1e32f55e98fc408a9d1fc27c0ba43243
  lega-seriea-pp-cli standings --agent`, "\n"),
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := fmt.Sprintf("/v1/%s/football/seasons/%s/standings/overall", project, seasonID)
			data, _, err := resolveRead(cmd.Context(), c, flags, "football", false, path, nil, nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}

			if flags.asJSON || !isTerminal(cmd.OutOrStdout()) {
				return flags.printJSON(cmd, json.RawMessage(data))
			}

			return printStandingsTable(cmd.OutOrStdout(), data)
		},
	}

	cmd.Flags().StringVar(&seasonID, "season", defaultSeasonID, "Season ID (use 'football get' to list seasons)")
	cmd.Flags().StringVar(&project, "project", defaultProjectCode, "Project code")
	return cmd
}

type standingTeam struct {
	ShortName string           `json:"shortName"`
	Stats     []map[string]any `json:"stats"`
}

type standingsResp struct {
	Standings []struct {
		Teams []standingTeam `json:"teams"`
	} `json:"standings"`
}

func printStandingsTable(w io.Writer, data []byte) error {
	var resp standingsResp
	if err := json.Unmarshal(data, &resp); err != nil || len(resp.Standings) == 0 {
		fmt.Fprintln(w, string(data))
		return nil
	}

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "#\tTeam\tP\tW\tD\tL\tGF\tGA\tGD\tPTS")
	fmt.Fprintln(tw, "-\t----\t-\t-\t-\t-\t--\t--\t--\t---")

	for _, team := range resp.Standings[0].Teams {
		sm := make(map[string]any)
		for _, s := range team.Stats {
			if id, ok := s["statsId"].(string); ok {
				sm[id] = s["statsValue"]
			}
		}

		fmt.Fprintf(tw, "%v\t%s\t%v\t%v\t%v\t%v\t%v\t%v\t%v\t%v\n",
			sm["rank"], team.ShortName,
			sm["matches-played"], sm["win"], sm["draw"], sm["lose"],
			sm["goals-for"], sm["goals-against"], sm["goal-difference"], sm["points"])
	}
	return tw.Flush()
}

// --- matches command ---

func newMatchesCmd(flags *rootFlags) *cobra.Command {
	var seasonID string
	var project string
	var live bool
	var matchday int

	cmd := &cobra.Command{
		Use:   "matches",
		Short: "Match schedule, results, and live scores",
		Example: strings.Trim(`
  lega-seriea-pp-cli matches --live
  lega-seriea-pp-cli matches --matchday 37
  lega-seriea-pp-cli matches --json
  lega-seriea-pp-cli matches --agent`, "\n"),
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}

			var path string
			params := map[string]string{}
			if live {
				path = fmt.Sprintf("/v1/%s/football/seasons/%s/matches/current", project, seasonID)
			} else {
				path = fmt.Sprintf("/v1/%s/football/seasons/%s/matches", project, seasonID)
				if matchday > 0 {
					params["matchday"] = fmt.Sprintf("%d", matchday)
				}
			}

			data, _, err := resolveRead(cmd.Context(), c, flags, "football", true, path, params, nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			return flags.printJSON(cmd, json.RawMessage(data))
		},
	}

	cmd.Flags().StringVar(&seasonID, "season", defaultSeasonID, "Season ID")
	cmd.Flags().StringVar(&project, "project", defaultProjectCode, "Project code")
	cmd.Flags().BoolVar(&live, "live", false, "Show only current round (live/upcoming)")
	cmd.Flags().IntVar(&matchday, "matchday", 0, "Filter by matchday number (e.g. 37)")
	return cmd
}

// --- scorers command ---

func newScorersCmd(flags *rootFlags) *cobra.Command {
	var seasonID string
	var project string
	var top int

	cmd := &cobra.Command{
		Use:   "scorers",
		Short: "Top scorers and assists leaders for the season",
		Example: strings.Trim(`
  lega-seriea-pp-cli scorers
  lega-seriea-pp-cli scorers --top 10 --json
  lega-seriea-pp-cli scorers --json --select players.name,players.goals,players.assists
  lega-seriea-pp-cli scorers --agent`, "\n"),
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := fmt.Sprintf("/v1/%s/football/seasons/%s/stats/players", project, seasonID)
			params := map[string]string{"orderBy": "goals", "direction": "desc"}
			if top > 0 {
				params["pageNumElement"] = fmt.Sprintf("%d", top)
			}
			data, _, err := resolveRead(cmd.Context(), c, flags, "football", false, path, params, nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}

			if flags.asJSON || !isTerminal(cmd.OutOrStdout()) {
				return flags.printJSON(cmd, json.RawMessage(data))
			}

			return printScorersTable(cmd.OutOrStdout(), data, top)
		},
	}

	cmd.Flags().StringVar(&seasonID, "season", defaultSeasonID, "Season ID")
	cmd.Flags().StringVar(&project, "project", defaultProjectCode, "Project code")
	cmd.Flags().IntVar(&top, "top", 20, "Number of players to show")
	return cmd
}

type playerStatsEntry struct {
	ShortName string         `json:"shortName"`
	Team      map[string]any `json:"team"`
	Stats     []map[string]any `json:"stats"`
}

type playerStatsResp struct {
	Players []playerStatsEntry `json:"players"`
}

func printScorersTable(w io.Writer, data []byte, top int) error {
	var resp playerStatsResp
	if err := json.Unmarshal(data, &resp); err != nil {
		fmt.Fprintln(w, string(data))
		return nil
	}

	type row struct {
		name    string
		team    string
		goals   float64
		assists float64
		mins    float64
	}
	var rows []row
	for _, p := range resp.Players {
		sm := make(map[string]float64)
		for _, s := range p.Stats {
			id, _ := s["statsId"].(string)
			sm[id] = toFloat(s["statsValue"])
		}
		name := p.ShortName
		teamName, _ := p.Team["shortName"].(string)
		rows = append(rows, row{name: name, team: teamName, goals: sm["goals"], assists: sm["assists"], mins: sm["minutes-played"]})
	}

	sort.Slice(rows, func(i, j int) bool {
		if rows[i].goals != rows[j].goals {
			return rows[i].goals > rows[j].goals
		}
		return rows[i].assists > rows[j].assists
	})

	if top > 0 && len(rows) > top {
		rows = rows[:top]
	}

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "#\tPlayer\tTeam\tGoals\tAssists\tMins")
	fmt.Fprintln(tw, "-\t------\t----\t-----\t-------\t----")
	for i, r := range rows {
		fmt.Fprintf(tw, "%d\t%s\t%s\t%.0f\t%.0f\t%.0f\n", i+1, r.name, r.team, r.goals, r.assists, r.mins)
	}
	return tw.Flush()
}

func mustMarshal(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

// toFloat converts a JSON-decoded value (float64, string number, or json.Number) to float64.
func toFloat(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case json.Number:
		f, _ := n.Float64()
		return f
	case string:
		var f float64
		_ = json.Unmarshal([]byte(n), &f)
		return f
	}
	b, _ := json.Marshal(v)
	var f float64
	_ = json.Unmarshal(b, &f)
	return f
}
