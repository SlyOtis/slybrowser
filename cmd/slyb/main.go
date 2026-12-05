package main

import (
	"fmt"
	"os"

	"github.com/nimling/nimbody/cli"
	slybrowser "github.com/slyotis/slybrowser"
	"github.com/slyotis/slybrowser/internal/slyb"
	"github.com/spf13/cobra"
)

func main() {
	root := &cobra.Command{
		Use:     "slyb",
		Short:   "Control the slybrowser build of Zen: tabs, folders, spaces, sidebar, history and Claude sorting",
		Version: slyb.GetVersion(),
		Args:    cobra.NoArgs,
		Annotations: map[string]string{
			cli.AnnotationMCPInstructions: "The slyb tools drive Slyb, the user's own Zen browser, on this Mac over its local socket: tabs, groups, spaces, history and sorting. Tab ids reset when Slyb restarts, so read them with tab_get first. A tool that changes or deletes needs the user's confirmation first.",
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := fmt.Fprint(cmd.OutOrStdout(), slybrowser.Skill)
			return err
		},
	}
	defaultHelp := root.HelpFunc()
	root.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		if cmd == root {
			fmt.Fprint(cmd.OutOrStdout(), slybrowser.Skill)
			return
		}
		defaultHelp(cmd, args)
	})
	slyb.AddFlags(root)

	root.AddCommand(
		slyb.NewStatusCommand(),
		slyb.NewTabCommand(),
		slyb.NewGroupCommand(),
		slyb.NewOrganizeCommand(),
		slyb.NewFindingCommand(),
		slyb.NewAppsCommand(),
		slyb.NewProfileCommand(),
		slyb.NewWelcomeCommand(),
		slyb.NewSummaryCommand(),
		slyb.NewActionCommand(),
		slyb.NewRuleCommand(),
		slyb.NewForgottenCommand(),
		slyb.NewWorkCommand(),
		slyb.NewPageCommand(),
		slyb.NewLiveCommand(),
		slyb.NewDownloadCommand(),
		slyb.NewThemeCommand(),
		slyb.NewSuggestionCommand(),
		slyb.NewWorkspaceCommand(),
		slyb.NewSpaceCommand(),
		slyb.NewSidebarCommand(),
		slyb.NewHistoryCommand(),
		slyb.NewSearchCommand(),
		slyb.NewProjectCommand(),
		slyb.NewOrganizationCommand(),
		slyb.NewEvalCommand(),
		slyb.NewRestartCommand(),
		slyb.NewRemoteCommand(),
		slyb.NewSettingsCommand(),
		slyb.NewBrowserCommand(slybrowser.Assets),
		slyb.NewInstallCommand(slybrowser.Browser, slybrowser.Assets),
	)
	root.AddCommand(cli.SkillTreeCommand("slyb", slybrowser.SkillTree))
	root.AddCommand(cli.PluginCommand(cli.Plugin{
		Name:        "slyb",
		Owner:       "Slytech",
		Description: "Control the slybrowser build of Zen from Claude: tabs, folders, spaces, sidebar, history and Claude sorting",
		Skill:       slybrowser.Skill,
		Tree:        slybrowser.SkillTree,
		Version:     slyb.GetVersion,
		Hosts:       []cli.Host{cli.Claude, cli.Codex, cli.Gemini, cli.OpenCode, cli.Desktop, cli.ChatGPT, cli.Antigravity},
	}))
	root.AddCommand(cli.MCPCommand(root, "slyb", slyb.GetVersion))
	root.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print the slyb build version",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := fmt.Fprintln(cmd.OutOrStdout(), slyb.GetVersion())
			return err
		},
	})

	os.Exit(cli.Execute(root))
}
