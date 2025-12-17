package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string

// RootCmd represents the base command when called without any subcommands
var RootCmd = &cobra.Command{
	Use:   "spotifybackup",
	Short: "A tool to backup your Spotify saved tracks and playlists",
	Run:   backupFunc,
}

// Execute adds all child commands to the root command sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	if err := RootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	RootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.spotifybackup.yaml)")

	// OAuth port configuration
	RootCmd.PersistentFlags().IntP("oauth-port", "p", 5000, "Port for OAuth callback server (can also set SPOTIFY_OAUTH_PORT)")
	viper.BindPFlag("oauth-port", RootCmd.PersistentFlags().Lookup("oauth-port"))
	viper.BindEnv("oauth-port", "SPOTIFY_OAUTH_PORT")

	// Custom TLS certificate (optional)
	RootCmd.PersistentFlags().String("tls-cert", "", "Path to TLS certificate file (optional, can also set SPOTIFY_TLS_CERT)")
	viper.BindPFlag("tls-cert", RootCmd.PersistentFlags().Lookup("tls-cert"))
	viper.BindEnv("tls-cert", "SPOTIFY_TLS_CERT")

	// Custom TLS key (optional)
	RootCmd.PersistentFlags().String("tls-key", "", "Path to TLS key file (optional, can also set SPOTIFY_TLS_KEY)")
	viper.BindPFlag("tls-key", RootCmd.PersistentFlags().Lookup("tls-key"))
	viper.BindEnv("tls-key", "SPOTIFY_TLS_KEY")
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if cfgFile != "" { // enable ability to specify config file via flag
		viper.SetConfigFile(cfgFile)
	}

	viper.SetConfigName(".spotifybackup") // name of config file (without extension)
	viper.AddConfigPath("$HOME")          // adding home directory as first search path
	viper.AutomaticEnv()                  // read in environment variables that match

	// If a config file is found, read it in.
	if err := viper.ReadInConfig(); err == nil {
		fmt.Println("Using config file:", viper.ConfigFileUsed())
	}
}
