package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// convert2modCmd represents the convert2mod command
var convert2modCmd = &cobra.Command{
	Use:   "convert2mod [file/directory]",
	Short: "Convert JSON files to MOD",
	Long: `Convert JSON files back to MOD format.
This command can process a single file or all files in a directory.
It will convert files like .menu.json back to .menu, .mate.json/.mat.json back to their original extension, etc.
KCES parts JSON files are also supported: .menuassets.json, .materialassets.json,
.pmatassets.json, and KCES .model.json.

KCES standalone Unity object JSON includes .mskces.json, .tex.json and .mmesh.json.
Use convert2tex for images that need COM3D2 TEX output.

Examples:
  MeidoSerialization convert2mod example.menu.json
  MeidoSerialization convert2mod ./json_directory`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path := args[0]

		if isDirectory(path) {
			fmt.Printf("Processing directory: %s\n", path)
			return processDirectoryConcurrent(path, convertToMod, func(p string) bool {
				return fileTypeFilter(p) && isConvertibleEditingJSONFile(p)
			})
		}

		return processFile(path, convertToMod)
	},
}

// init 保留转原生 MOD 命令的初始化扩展点
// init retains the initialization extension point for the native-MOD conversion command
func init() {
	// Add any command-specific flags here
}
