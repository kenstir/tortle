/*
Copyright © 2025 Kenneth H. Cox
*/
package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/kenstir/tortle/internal"
)

var qbitMoveCmd = &cobra.Command{
	Use:     "move path hash...",
	Aliases: []string{"mv"},
	Short:   "Move torrent",
	Args:    cobra.MinimumNArgs(2),
	PreRun:  qbitMoveCmdInit,
	Run:     qbitMoveCmdRun,
}

func init() {
	qbitCmd.AddCommand(qbitMoveCmd)

	qbitMoveCmd.Flags().BoolP("force", "f", false, "Force move")
}

func qbitMoveCmdInit(cmd *cobra.Command, args []string) {
	viper.BindPFlag(qbitKey("move.force"), cmd.Flags().Lookup("force"))
}

func qbitMoveCmdRun(cmd *cobra.Command, args []string) {
	// get args
	path := args[0]
	var hashes []string
	hashes = append(hashes, args[1:]...)

	// get the flags
	force := viper.GetBool(qbitKey("move.force"))

	// OMG, msys does path conversion, turning "/a" into "c:/Program Files/Git/a".
	// Do not allow this.
	if os.Getenv("MSYSTEM") != "" {
		if os.Getenv("MSYS_NO_PATHCONV") != "1" {
			logf("Warning: MSYS2 path conversion in effect, path=%s\n", path)
			if !force {
				fatalError(fmt.Errorf("Rerun with MSYS_NO_PATHCONV=1 or --force to allow it\n"))
			}
		}
	}

	// create a qbit client
	client := qbitCreateClient()

	// move
	err := qbitMove(context.Background(), client, hashes, path)
	if err != nil {
		fatalError(err)
	}
}

func qbitMove(ctx context.Context, client internal.QbitClientInterface, hashes []string, path string) error {
	// connect
	err := client.LoginCtx(ctx)
	if err != nil {
		return err
	}

	// move
	logf("Requesting move of %d torrents to \"%s\"\n", len(hashes), path)
	err = client.SetLocationCtx(ctx, hashes, path)
	if err != nil {
		return err
	}

	return nil
}
