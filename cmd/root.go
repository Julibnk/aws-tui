package cmd

import (
	"errors"
	"fmt"
	"log/slog"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/julibnk/aws-tui/internal/ui"
	"github.com/julibnk/aws-tui/internal/ui/common"
	"github.com/spf13/cobra"
)

var (
	profile string
	region  string
)

var profileError = errors.New("Invalid profile")
var regionError = errors.New("Invalid region")

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "taws [service]",
	Short: "Aws tui",

	Long: `A longer description that spans multiple lines and likely contains
examples and usage of using your application. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,

	ValidArgs: []cobra.Completion{
		"cloudwatch",
		"s3",
		"ecs",
		"ecr",
	},

	Args: func(cmd *cobra.Command, args []string) error {
		fmt.Println("args", args)
		if len(args) == 0 {
			return nil
		}

		if err := cobra.ExactArgs(1)(cmd, args); err != nil {
			return err
		}

		if page := common.GetPageByName(args[0]); page == nil {
			return fmt.Errorf("Argument %s not supported", args[0])
		}

		return nil
	},

	// Uncomment the following line if your bare application
	// has an action associated with it:
	Run: func(cmd *cobra.Command, args []string) {
		var file *os.File
		var err error

		profile := cmd.Flag("profile").Value.String()
		region := cmd.Flag("region").Value.String()

		if profile == "" {
			//TODO: Read default from configuration
			fmt.Fprintln(os.Stderr, profileError)
			os.Exit(1)
		}

		if region == "" {
			fmt.Fprintln(os.Stderr, regionError)
			os.Exit(1)
		}

		model := ui.NewModel(profile, region)
		if len(args) > 0 {
			model.SetVisiblePage(common.GetPageByName(args[0]))
		} else {
			model.SetShowServiceList(true)
		}

		p := tea.NewProgram(&model)

		if file, err = initLogger("./tmp/log.log", slog.LevelDebug); err != nil {
			panic(err)
		}

		if file != nil {
			// defer file.Close()
		}

		if _, err := p.Run(); err != nil {
			panic(err)
		}

	},
}

//	var serviceCmd = &cobra.Command{
//		Use:   "[service]",
//		Short: "Aws tui",
//
//		Long: `A longer description that spans multiple lines and likely contains
//
// examples and usage of using your application. For example:
//
// Cobra is a CLI library for Go that empowers applications.
// This application is a tool to generate the needed files
// to quickly create a Cobra application.`,
//
//		// Uncomment the following line if your bare application
//		// has an action associated with it:
//		Run: func(cmd *cobra.Command, args []string) {
//			var file *os.File
//			var err error
//			profile := cmd.Flag("profile").Value.String()
//			region := cmd.Flag("region").Value.String()
//
//			slog.Warn("serviceCmd")
//			if profile == "" {
//				//TODO: Read default from configuration
//				fmt.Fprintln(os.Stderr, profileError)
//				os.Exit(1)
//			}
//
//			if region == "" {
//				fmt.Fprintln(os.Stderr, regionError)
//				os.Exit(1)
//			}
//			// servicelist.ChangePageMsg
//			model := ui.NewModel(profile, region)
//
//			p := tea.NewProgram(&model)
//
//			if file, err = initLogger("./tmp/log.log", slog.LevelDebug); err != nil {
//				panic(err)
//			}
//			slog.Debug("args", "args", args)
//			if file != nil {
//				// defer file.Close()
//			}
//
//			if _, err := p.Run(); err != nil {
//				panic(err)
//			}
//
//		},
//	}
//
// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {

	err := rootCmd.Execute()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.cobra.yaml)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.

	//Retrive the profile flag

	rootCmd.PersistentFlags().StringVar(&profile, "profile", "", "Set aws profile")
	rootCmd.PersistentFlags().StringVar(&region, "region", "", "Set aws region")
	// rootCmd.AddCommand(serviceCmd)
}

func initLogger(filename string, lvl slog.Level) (*os.File, error) {

	file, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)

	if err != nil {
		return nil, err
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(file, &slog.HandlerOptions{
		AddSource: true,
		Level:     lvl})))

	return file, nil
	// logInstance = &logger{level: slog.LevelInfo}
	// logInstance.SetFile(file)
	// logInstance.SetLevel(lvl)
}
