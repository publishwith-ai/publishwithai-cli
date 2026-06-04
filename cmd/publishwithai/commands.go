package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newShareCmd(a *app) *cobra.Command {
	var ttl int
	var to, access string
	var jsonFlag bool
	c := &cobra.Command{
		Use:   "share <slug>",
		Short: "Create a share link for an artifact",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			cl, err := a.newClient()
			if err != nil {
				return err
			}
			body := map[string]any{}
			if ttl > 0 {
				body["ttl_hours"] = ttl
			}
			if to != "" {
				body["recipient_email"] = to
			}
			if access != "" {
				body["access"] = access
			}
			raw, err := cl.Share(args[0], body)
			if err != nil {
				return err
			}
			a.render(raw, jsonField(raw, "share_url"), jsonFlag)
			return nil
		},
	}
	c.Flags().IntVar(&ttl, "ttl", 0, "link TTL in hours (0 = no expiry)")
	c.Flags().StringVar(&to, "to", "", "recipient email (restricts the link)")
	c.Flags().StringVar(&access, "access", "", "access mode (default open)")
	c.Flags().BoolVar(&jsonFlag, "json", false, "output raw JSON")
	return c
}

func newStatusCmd(a *app) *cobra.Command {
	var online, offline, jsonFlag bool
	c := &cobra.Command{
		Use:   "status <slug>",
		Short: "Take an artifact online or offline",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if online == offline {
				return fmt.Errorf("specify exactly one of --online or --offline")
			}
			cl, err := a.newClient()
			if err != nil {
				return err
			}
			id, err := resolveSlug(cl, args[0])
			if err != nil {
				return err
			}
			raw, err := cl.Call("set_published", map[string]any{"artifact_id": id, "published": online})
			if err != nil {
				return err
			}
			state := "offline"
			if online {
				state = "online"
			}
			a.render(raw, fmt.Sprintf("%s is now %s", args[0], state), jsonFlag)
			return nil
		},
	}
	c.Flags().BoolVar(&online, "online", false, "publish the artifact")
	c.Flags().BoolVar(&offline, "offline", false, "unpublish the artifact")
	c.Flags().BoolVar(&jsonFlag, "json", false, "output raw JSON")
	return c
}

func newListCmd(a *app) *cobra.Command {
	var jsonFlag bool
	c := &cobra.Command{
		Use:   "list [query]",
		Short: "List your artifacts",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			cl, err := a.newClient()
			if err != nil {
				return err
			}
			var q string
			if len(args) == 1 {
				q = args[0]
			}
			raw, err := cl.ListArtifacts(q)
			if err != nil {
				return err
			}
			a.render(raw, humanList(raw), jsonFlag)
			return nil
		},
	}
	c.Flags().BoolVar(&jsonFlag, "json", false, "output raw JSON")
	return c
}

func newSearchCmd(a *app) *cobra.Command {
	var limit int
	var jsonFlag bool
	c := &cobra.Command{
		Use:   "search <query>",
		Short: "Full-text search across your artifacts",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			cl, err := a.newClient()
			if err != nil {
				return err
			}
			raw, err := cl.Search(args[0], limit)
			if err != nil {
				return err
			}
			a.render(raw, string(raw), jsonFlag)
			return nil
		},
	}
	c.Flags().IntVar(&limit, "limit", 0, "maximum number of results")
	c.Flags().BoolVar(&jsonFlag, "json", false, "output raw JSON")
	return c
}

func newDocsCmd(a *app) *cobra.Command {
	var jsonFlag bool
	c := &cobra.Command{
		Use:   "docs [topic]",
		Short: "Print the authoring docs",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			cl, err := a.newClient()
			if err != nil {
				return err
			}
			var topic string
			if len(args) == 1 {
				topic = args[0]
			}
			raw, err := cl.Call("docs", map[string]any{"topic": topic})
			if err != nil {
				return err
			}
			a.render(raw, string(raw), jsonFlag)
			return nil
		},
	}
	c.Flags().BoolVar(&jsonFlag, "json", false, "output raw JSON")
	return c
}

func newCallCmd(a *app) *cobra.Command {
	var strArgs, jsonArgs []string
	c := &cobra.Command{
		Use:   "call <action>",
		Short: "Invoke any REST action directly (generic escape hatch, full parity)",
		Long: `Invoke any publishwith.ai action by name with arbitrary arguments.

This forwards {action, ...args} to the generic dispatcher, so every action the
MCP tool and REST API expose is reachable here, even ones without a dedicated
subcommand. Output is always the raw JSON result.

Examples:
  publishwithai call list_tables --arg artifact_id=ab12
  publishwithai call execute_sql --arg artifact_id=ab12 --arg sql="SELECT 1" --arg-json params='[]'`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			params, err := parseArgs(strArgs, jsonArgs)
			if err != nil {
				return err
			}
			cl, err := a.newClient()
			if err != nil {
				return err
			}
			raw, err := cl.Call(args[0], params)
			if err != nil {
				return err
			}
			// Generic result is always raw JSON (forced via jsonFlag=true).
			a.render(raw, string(raw), true)
			return nil
		},
	}
	c.Flags().StringArrayVar(&strArgs, "arg", nil, "string argument key=value (repeatable)")
	c.Flags().StringArrayVar(&jsonArgs, "arg-json", nil, "JSON argument key=<json> (repeatable)")
	return c
}

// registerCommands attaches every subcommand to root.
func registerCommands(root *cobra.Command, a *app) {
	root.AddCommand(
		newPublishCmd(a),
		newShareCmd(a),
		newStatusCmd(a),
		newListCmd(a),
		newSearchCmd(a),
		newDocsCmd(a),
		newCallCmd(a),
	)
}
