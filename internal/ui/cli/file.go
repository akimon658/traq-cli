package cli

import (
	"uuid"

	"github.com/spf13/cobra"

	"github.com/akimon658/traq-cli/internal/domain/file"
	"github.com/akimon658/traq-cli/internal/foundation/config"
	"github.com/akimon658/traq-cli/internal/foundation/exit"
	"github.com/akimon658/traq-cli/internal/ui/view"
)

func newFileCmd(
	newEnv func() *config.Env,
	resolve resolveFunc,
	flags *globalFlags,
) *cobra.Command {
	fileCmd := &cobra.Command{
		Use:     "file",
		Aliases: []string{"files"},
		Short:   "ファイル操作サブコマンド",
	}
	fileCmd.AddCommand(newFileDownloadCmd(newEnv, resolve, flags))
	return fileCmd
}

func newFileDownloadCmd(
	newEnv func() *config.Env,
	resolve resolveFunc,
	flags *globalFlags,
) *cobra.Command {
	var (
		out   string
		force bool
	)
	downloadCmd := &cobra.Command{
		Use:   "download <file-id>",
		Short: "ファイルをダウンロードする",
		Long: `<file-id> はファイル UUID です。
--out を省略するとカレントディレクトリに元のファイル名で保存します。
--out に既存のディレクトリを指定すると、その中に元のファイル名で保存します。
保存先の親ディレクトリは自動作成しません。
既存ファイルは --force を指定しない限り上書きしません。`,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(1)(cmd, args); err != nil {
				return exit.UsageError(err)
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			fileID, err := uuid.Parse(args[0])
			if err != nil {
				return exit.Usagef("invalid file ID: %v", err)
			}
			e := newEnv()
			flags.apply(cmd, e)
			api, err := resolve(cmd, e)
			if err != nil {
				return err
			}
			res, err := file.NewService(api).
				Download(cmd.Context(), file.DownloadOptions{
					FileID: fileID,
					Out:    out,
					Force:  force,
				})
			if err != nil {
				return err
			}
			return view.WriteFileSaved(cmd.OutOrStdout(), res)
		},
	}
	downloadCmd.Flags().
		StringVar(&out, "out", "", "保存先のファイルまたはディレクトリ (省略時はカレントディレクトリ)")
	downloadCmd.Flags().BoolVar(&force, "force", false, "既存ファイルを上書きする")
	return downloadCmd
}
