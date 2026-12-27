package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
)

var propertiesCmd = &cobra.Command{
	Use:   "ppt [folder name]",
	Short: "View folder properties",
	Long:  `Display properties of a folder such as size, modified time, and permissions.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		folderName := args[0]
		fullPath := filepath.Join(dir, folderName)

		info, err := os.Stat(fullPath)
		if os.IsNotExist(err) {
			fmt.Printf("Folder '%s' does not exist\n", folderName)
			return err
		}

		if !info.IsDir() {
			fmt.Printf("'%s' is not a folder\n", folderName)
			return errors.New("directory provided is not a folder")
		}

		var size int64
		filepath.Walk(fullPath, func(_ string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if !info.IsDir() {
				size += info.Size()
			}
			return nil
		})

		var fileCount, folderCount int
		filepath.Walk(fullPath, func(_ string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() {
				folderCount++
			} else {
				fileCount++
			}
			return nil
		})

		out := cmd.OutOrStdout()
		fmt.Fprintf(out, "Properties for folder '%s':\n", folderName)
		fmt.Fprintf(out, "  Path: %s\n", fullPath)
		fmt.Fprintf(out, "  Size: %d bytes\n", size)
		fmt.Fprintf(out, "  Modified: %s\n", formatTime(info.ModTime()))
		fmt.Fprintf(out, "  Permissions: %s\n", info.Mode().String())
		fmt.Fprintf(out, "  Files: %d\n", fileCount)
		fmt.Fprintf(out, "  Subfolders: %d\n", folderCount-1)

		return nil
	},
}

func formatTime(t time.Time) string {
	return t.Format("Jan 02, 2006 15:04:05")
}

func init() {
	RootCmd.AddCommand(propertiesCmd)
}
