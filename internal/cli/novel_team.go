package cli

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

// --- team command group ---

func newTeamCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "team",
		Short: "Team info: profile, stats, roster, coaches, goal breakdown",
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}
	cmd.AddCommand(newTeamStatsCmd(flags))
	cmd.AddCommand(newTeamRosterCmd(flags))
	cmd.AddCommand(newTeamCoachesCmd(flags))
	cmd.AddCommand(newTeamGoalsCmd(flags))
	cmd.AddCommand(newTeamAdvancedCmd(flags))
	cmd.AddCommand(newTeamCompareCmd(flags))
	return cmd
}

func newTeamStatsCmd(flags *rootFlags) *cobra.Command {
	var seasonID string
	var project string
	cmd := &cobra.Command{
		Use:   "stats <teamId>",
		Short: "Season stats for a team: goals, clean sheets, possession",
		Example: strings.Trim(`
  lega-seriea-pp-cli team stats serie-a::Football_Team::a55dcc2058e94976b572262fc564a74c
  lega-seriea-pp-cli team stats <teamId> --json --agent`, "\n"),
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
			path := fmt.Sprintf("/v1/%s/football/seasons/%s/stats/teams/%s", project, seasonID, args[0])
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

func newTeamRosterCmd(flags *rootFlags) *cobra.Command {
	var project string
	cmd := &cobra.Command{
		Use:   "roster <teamId>",
		Short: "Full squad roster with player details",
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
			path := fmt.Sprintf("/v1/%s/football/teams/%s/roster", project, args[0])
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

func newTeamCoachesCmd(flags *rootFlags) *cobra.Command {
	var project string
	cmd := &cobra.Command{
		Use:   "coaches <teamId>",
		Short: "Head coach and technical staff for a team",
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
			path := fmt.Sprintf("/v1/%s/football/teams/%s/coaches", project, args[0])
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

func newTeamGoalsCmd(flags *rootFlags) *cobra.Command {
	var seasonID string
	var project string
	cmd := &cobra.Command{
		Use:   "goals",
		Short: "Goal breakdown by time period for all teams",
		Example: strings.Trim(`
  lega-seriea-pp-cli team goals
  lega-seriea-pp-cli team goals --json`, "\n"),
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := fmt.Sprintf("/v1/%s/football/seasons/%s/stats/teams/goalBreakdown", project, seasonID)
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

func newTeamAdvancedCmd(flags *rootFlags) *cobra.Command {
	var seasonID string
	var project string
	cmd := &cobra.Command{
		Use:   "advanced",
		Short: "Advanced stats for all teams: pressing, ball recovery, set pieces",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := fmt.Sprintf("/v1/%s/football/seasons/%s/stats/advanced", project, seasonID)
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

func newTeamCompareCmd(flags *rootFlags) *cobra.Command {
	var seasonID string
	var project string
	var teamB string
	cmd := &cobra.Command{
		Use:   "compare <teamId>",
		Short: "Side-by-side team stats comparison (requires --vs)",
		Example: strings.Trim(`
  lega-seriea-pp-cli team compare <teamIdA> --vs <teamIdB> --json
  lega-seriea-pp-cli team compare <teamIdA> --vs <teamIdB> --agent`, "\n"),
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			if teamB == "" {
				return usageErr(fmt.Errorf("--vs <teamId> is required for comparison"))
			}
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := fmt.Sprintf("/v1/%s/football/seasons/%s/stats/teams/compare", project, seasonID)
			params := map[string]string{
				"teamIds": args[0] + "," + teamB,
			}
			data, _, err := resolveRead(cmd.Context(), c, flags, "football", false, path, params, nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			return flags.printJSON(cmd, json.RawMessage(data))
		},
	}
	cmd.Flags().StringVar(&seasonID, "season", defaultSeasonID, "Season ID")
	cmd.Flags().StringVar(&project, "project", defaultProjectCode, "Project code")
	cmd.Flags().StringVar(&teamB, "vs", "", "Second team ID to compare against")
	return cmd
}
