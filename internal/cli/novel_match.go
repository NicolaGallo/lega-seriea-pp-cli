package cli

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

// --- match command group ---

func newMatchCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "match",
		Short: "Match analysis: facts, lineups, player stats, shot map, VAR, formations",
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}
	cmd.AddCommand(newMatchFactsCmd(flags))
	cmd.AddCommand(newMatchLineupsCmd(flags))
	cmd.AddCommand(newMatchPlayerStatsCmd(flags))
	cmd.AddCommand(newMatchShotMapCmd(flags))
	cmd.AddCommand(newMatchVarCmd(flags))
	cmd.AddCommand(newMatchFormationCmd(flags))
	cmd.AddCommand(newMatchPreviewCmd(flags))
	cmd.AddCommand(newMatchFeedCmd(flags))
	cmd.AddCommand(newMatchWinProbCmd(flags))
	cmd.AddCommand(newMatchMomentumCmd(flags))
	return cmd
}

func newMatchFactsCmd(flags *rootFlags) *cobra.Command {
	var seasonID string
	var project string
	cmd := &cobra.Command{
		Use:   "facts <matchId>",
		Short: "Match summary: goals, cards, corners, possession",
		Example: strings.Trim(`
  lega-seriea-pp-cli match facts serie-a::Football_Match::840c647126df44c98ae44cdd46e05bb1
  lega-seriea-pp-cli match facts <matchId> --json`, "\n"),
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := fmt.Sprintf("/v1/%s/football/seasons/%s/match/%s/matchfacts", project, seasonID, args[0])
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

func newMatchLineupsCmd(flags *rootFlags) *cobra.Command {
	var project string
	cmd := &cobra.Command{
		Use:   "lineups <matchId>",
		Short: "Starting XI, substitutes, and formations for both teams",
		Example: strings.Trim(`
  lega-seriea-pp-cli match lineups <matchId> --json
  lega-seriea-pp-cli match lineups <matchId> --agent`, "\n"),
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := fmt.Sprintf("/v1/%s/football/seasons/%s/matches/%s/lineups", project, defaultSeasonID, args[0])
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

func newMatchPlayerStatsCmd(flags *rootFlags) *cobra.Command {
	var seasonID string
	var project string
	cmd := &cobra.Command{
		Use:   "playerstats <matchId>",
		Short: "Individual player stats for every player in the match",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := fmt.Sprintf("/v1/%s/football/seasons/%s/match/%s/playerstats", project, seasonID, args[0])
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

func newMatchShotMapCmd(flags *rootFlags) *cobra.Command {
	var seasonID string
	var project string
	cmd := &cobra.Command{
		Use:   "shotmap <matchId>",
		Short: "Shot map with on/off-target shots and coordinates",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := fmt.Sprintf("/v1/%s/football/seasons/%s/match/%s/shotMap", project, seasonID, args[0])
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

func newMatchVarCmd(flags *rootFlags) *cobra.Command {
	var seasonID string
	var project string
	cmd := &cobra.Command{
		Use:   "var <matchId>",
		Short: "All VAR review decisions in the match",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := fmt.Sprintf("/v1/%s/football/seasons/%s/match/%s/VAR", project, seasonID, args[0])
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

func newMatchFormationCmd(flags *rootFlags) *cobra.Command {
	var seasonID string
	var project string
	cmd := &cobra.Command{
		Use:   "formation <matchId>",
		Short: "Average player positions and formation during the match",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := fmt.Sprintf("/v1/%s/football/seasons/%s/match/%s/averageFormations", project, seasonID, args[0])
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

func newMatchPreviewCmd(flags *rootFlags) *cobra.Command {
	var seasonID string
	var project string
	cmd := &cobra.Command{
		Use:   "preview <matchId>",
		Short: "Pre-match preview with head-to-head and predicted lineups",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := fmt.Sprintf("/v1/%s/football/seasons/%s/match/%s/matchpreview", project, seasonID, args[0])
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

func newMatchFeedCmd(flags *rootFlags) *cobra.Command {
	var project string
	cmd := &cobra.Command{
		Use:   "feed <matchId>",
		Short: "Live event feed for the match (minute-by-minute)",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := fmt.Sprintf("/v1/%s/football/seasons/%s/matches/%s/feed", project, defaultSeasonID, args[0])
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

func newMatchWinProbCmd(flags *rootFlags) *cobra.Command {
	var seasonID string
	var project string
	cmd := &cobra.Command{
		Use:   "winprob <matchId>",
		Short: "Win probability percentages for home, draw, and away",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := fmt.Sprintf("/v1/%s/football/seasons/%s/match/%s/winprobability", project, seasonID, args[0])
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

func newMatchMomentumCmd(flags *rootFlags) *cobra.Command {
	var seasonID string
	var project string
	cmd := &cobra.Command{
		Use:   "momentum <matchId>",
		Short: "Match momentum graph data by minute",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := fmt.Sprintf("/v1/%s/football/seasons/%s/match/%s/momentum", project, seasonID, args[0])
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
