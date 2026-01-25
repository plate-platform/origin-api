package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "origin",
	Short: "Origin Service - Backend API for Infrastructure and Crossplane GitOps automation",
	Long: `Origin Service is the backend API server that handles:
- Environment stack management
- GitOps repository automation (clone, create YAML, push)
- Crossplane manifest generation
- ArgoCD integration for infrastructure provisioning
- VPC, subnet, and EKS cluster configuration`,
	Version: "1.0.0",
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	cobra.OnInitialize(initConfig)

	// Global flags
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is ./config.yaml)")
	rootCmd.PersistentFlags().String("port", "8081", "API server port")
	rootCmd.PersistentFlags().String("gitops-repo", "", "GitOps repository URL")
	rootCmd.PersistentFlags().String("gitops-branch", "main", "GitOps repository branch")
	rootCmd.PersistentFlags().String("git-token", "", "Git access token")
	rootCmd.PersistentFlags().String("work-dir", "/tmp/infrastructure-service", "Working directory for git operations")

	// Bind flags to viper
	viper.BindPFlag("port", rootCmd.PersistentFlags().Lookup("port"))
	viper.BindPFlag("gitops.repo", rootCmd.PersistentFlags().Lookup("gitops-repo"))
	viper.BindPFlag("gitops.branch", rootCmd.PersistentFlags().Lookup("gitops-branch"))
	viper.BindPFlag("gitops.token", rootCmd.PersistentFlags().Lookup("git-token"))
	viper.BindPFlag("work_dir", rootCmd.PersistentFlags().Lookup("work-dir"))
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		viper.AddConfigPath(".")
		viper.SetConfigType("yaml")
		viper.SetConfigName("config")
	}

	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err == nil {
		fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
	}
}
