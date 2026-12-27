package cmd_test

import (
	"bytes"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/ooizhenyi/rummage/cmd"
)

var _ = Describe("Properties Command", func() {
	It("should count every file and subfolder", func() {
		tempDir := GinkgoT().TempDir()
		folder := filepath.Join(tempDir, "box")
		Expect(os.MkdirAll(filepath.Join(folder, "sub"), 0755)).To(Succeed())
		for _, name := range []string{"a.txt", "b.txt", "sub/c.txt"} {
			Expect(os.WriteFile(filepath.Join(folder, name), []byte("hi"), 0644)).To(Succeed())
		}

		output := new(bytes.Buffer)
		cmd.RootCmd.SetOut(output)
		DeferCleanup(func() {
			cmd.RootCmd.SetOut(nil)
			Expect(cmd.RootCmd.PersistentFlags().Set("dir", ".")).To(Succeed())
		})
		cmd.RootCmd.SetArgs([]string{"ppt", "box", "-d", tempDir})

		Expect(cmd.RootCmd.Execute()).To(Succeed())
		Expect(output.String()).To(ContainSubstring("Files: 3\n"))
		Expect(output.String()).To(ContainSubstring("Subfolders: 1\n"))
		Expect(output.String()).To(ContainSubstring("Size: 6 bytes\n"))
	})
})
