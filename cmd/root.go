package cmd

import (
	"github.com/spf13/cobra"
)

var (
	strictMode bool
	fileType   string
)

// RootCmd 是未指定子命令时使用的 CLI 根命令 / RootCmd is the CLI root command used when no subcommand is specified
var RootCmd = &cobra.Command{
	Use:   "MeidoSerialization",
	Short: "MeidoSerialization CLI tool",
	Long: `MeidoSerialization CLI tool for converting between COM3D2 MOD files and JSON.
This tool can convert MOD files to JSON, JSON files to MOD files, and determine file types.
(For .tex, it is converted to image, for .nei, it is converted to .csv)

Supported file types include: .menu, .mate/.mat, .pmat, .col, .phy, .psk, .tex, .anm, .model, .nei

Github: https://github.com/MeidoPromotionAssociation/MeidoSerialization



MeidoSerialization CLI 工具，用于在 COM3D2 MOD 文件和 JSON 之间进行转换。
此工具可以将 MOD 文件转换为 JSON，也可以将 JSON 文件转换为 MOD 文件，并可识别文件类型。
（对于 .tex 则是转换为图片，对于 .nei 则是转换为 .csv)

支持的文件类型包括：.menu、.mate/.mat、.pmat、.col、.phy、.psk、.tex、.anm、.model、.nei

中文说明请查看在线文档：
Github：https://github.com/MeidoPromotionAssociation/MeidoSerialization
`,
	Run: func(cmd *cobra.Command, args []string) {
		// If no subcommand is provided, print help
		err := cmd.Help()
		if err != nil {
			return
		}
	},
	// 错误由 main 统一打印一次，这里关掉 cobra 的重复输出
	// Errors are printed once by main, so cobra's own copy is silenced here
	SilenceErrors: true,
	// 参数解析与参数个数校验都发生在 PersistentPreRunE 之前，因此参数错误仍然会打印用法，
	// 而 RunE 返回的运行时错误不再附带整段用法
	// Flag parsing and argument-count validation both run before PersistentPreRunE, so argument errors still print the usage while a runtime error returned by RunE no longer drags it along
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// 只改子命令自身，避免污染根命令的字段影响后续执行
		// Only the subcommand is changed so the root command's field stays clean for later executions
		if cmd.HasParent() {
			cmd.SilenceUsage = true
		}
		return nil
	},
}

// Execute 执行已经注册全部子命令和全局参数的 CLI 根命令
// Execute runs the CLI root command after all subcommands and global flags have been registered
func Execute() error {
	return RootCmd.Execute()
}

// init 注册全局参数和全部 CLI 子命令
// init registers global flags and every CLI subcommand
func init() {
	// Add global flags
	RootCmd.PersistentFlags().BoolVarP(&strictMode, "strict", "s", false, "Use strict mode for file type determination")
	RootCmd.PersistentFlags().StringVarP(&fileType, "type", "t", "", "Filter by file type (menu, mate, pmat, col, phy, psk, anm, model, tex, mskces, nei, csv, image) or '<type>.json' (e.g., 'menu.json')")

	RootCmd.AddCommand(convertCmd)
	RootCmd.AddCommand(convert2jsonCmd)
	RootCmd.AddCommand(convert2modCmd)
	RootCmd.AddCommand(determineCmd)
	RootCmd.AddCommand(versionCmd)
	RootCmd.AddCommand(convert2texCmd)
	RootCmd.AddCommand(convert2imageCmd)
	RootCmd.AddCommand(convert2texture2dCmd)
	RootCmd.AddCommand(convert2gltfCmd)
	RootCmd.AddCommand(gltf2modelCmd)
	RootCmd.AddCommand(convert2audioCmd)
	RootCmd.AddCommand(convert2neiCmd)
	RootCmd.AddCommand(convert2csvCmd)
	RootCmd.AddCommand(unpackArcCmd)
	RootCmd.AddCommand(packArcCmd)
	RootCmd.AddCommand(listArcCmd)
	RootCmd.AddCommand(extractArcCmd)
	RootCmd.AddCommand(listAbaCmd)
	RootCmd.AddCommand(unpackAbaCmd)
	RootCmd.AddCommand(packAbaCmd)
	RootCmd.AddCommand(listCtCmd)
	RootCmd.AddCommand(genCtCmd)
	RootCmd.AddCommand(inspectKcesCatalogCmd)
	RootCmd.AddCommand(serveCmd)
	RootCmd.AddCommand(mcpCmd)
}
