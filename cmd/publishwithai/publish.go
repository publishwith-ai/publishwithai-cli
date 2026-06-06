package main

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/publishwith-ai/publishwithai-cli/internal/clipub"
)

func newPublishCmd(a *app) *cobra.Command {
	var name, desc, mode string
	var jsonFlag bool

	c := &cobra.Command{
		Use:   "publish <dir>",
		Short: "Publish a local folder as an artifact (create or republish)",
		Long: `Pack a local folder and create-or-republish an artifact in one call.

Every file is uploaded base64-encoded; dotfiles, dot-directories, and file types
the server does not accept are skipped (and reported on stderr).`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			dir := args[0]
			files, skipped, err := clipub.PackDir(dir)
			if err != nil {
				return err
			}
			for _, s := range skipped {
				fmt.Fprintf(a.errOut, "skip %s (type not allowed)\n", s)
			}
			if len(files) == 0 {
				return fmt.Errorf("no publishable files in %s", dir)
			}
			cl, err := a.newClient()
			if err != nil {
				return err
			}
			raw, err := cl.Publish(clipub.PublishReq{Name: name, Mode: mode, Description: desc, Files: files})
			if err != nil {
				return err
			}
			a.render(raw, humanPublish(raw, name), jsonFlag)
			return nil
		},
	}
	c.Flags().StringVar(&name, "name", "", "artifact name (required)")
	c.Flags().StringVar(&desc, "description", "", "artifact description")
	c.Flags().StringVar(&mode, "mode", "static", "artifact mode: static or dynamic")
	c.Flags().BoolVar(&jsonFlag, "json", false, "output raw JSON instead of a human summary")
	_ = c.MarkFlagRequired("name")
	return c
}

func humanPublish(raw json.RawMessage, name string) string {
	var r struct {
		URL     string `json:"url"`
		Version int    `json:"version"`
	}
	_ = json.Unmarshal(raw, &r)
	return fmt.Sprintf("published %s -> %s (v%d)", name, r.URL, r.Version)
}
