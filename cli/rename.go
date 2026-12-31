package cli

import (
	"fmt"

	"github.com/rwmyers/agent-director/director"
	"github.com/spf13/cobra"
)

func newRenameCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "rename <director> <new name>",
		Short: "Change a director's name",
		Long: `Changes the name a director is listed under. Quote a name with spaces in it.

Only the label changes. The id stays the same, so an exported ` + director.EnvID + `
keeps working and running engagements are unaffected.

Names are unique within a root, so a name another director here already has is
refused.`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			roots, err := resolveRoots()
			if err != nil {
				return err
			}
			result, err := director.Rename(roots, args[0], args[1])
			if err != nil {
				return err
			}
			if opts.asJSON {
				return emit(result)
			}
			fmt.Printf("renamed %s from %q to %q\n", result.DirectorID, result.PreviousName, result.Name)
			return nil
		},
	}
}
