package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	app "mihomoTui/internal"
	"mihomoTui/internal/api"
	"mihomoTui/internal/utils"
)

var (
	appName    = "mihomoTui"
	appVersion = "v0.1.0"
)

func main() {
	versionFlag := flag.Bool("version", false, "Print application version and exit")
	shortVersionFlag := flag.Bool("v", false, "Print application version and exit (short)")
	urlFlag := flag.String("url", "", "Override Mihomo controller API URL (e.g. http://127.0.0.1:9090 or unix:///path/to.sock)")
	shortURLFlag := flag.String("u", "", "Override Mihomo controller API URL (short)")
	secretFlag := flag.String("secret", "", "Override Mihomo controller API secret")
	shortSecretFlag := flag.String("s", "", "Override Mihomo controller API secret (short)")
	themeFlag := flag.String("theme", "", "Override UI color theme (dark, light)")
	shortThemeFlag := flag.String("t", "", "Override UI color theme (short)")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "%s - Terminal UI client for Mihomo proxy\n\n", appName)
		fmt.Fprintf(os.Stderr, "Usage:\n")
		fmt.Fprintf(os.Stderr, "  %s [options]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	if *versionFlag || *shortVersionFlag {
		fmt.Printf("%s %s\n", appName, utils.GetEnvWithDefault("APP_VERSION", appVersion))
		return
	}

	// Resolve short/long override flags
	overrideURL := *urlFlag
	if overrideURL == "" {
		overrideURL = *shortURLFlag
	}
	overrideSecret := *secretFlag
	if overrideSecret == "" {
		overrideSecret = *shortSecretFlag
	}
	overrideTheme := *themeFlag
	if overrideTheme == "" {
		overrideTheme = *shortThemeFlag
	}

	// Initialize application logging
	shutdownLog := api.InitLogging()
	defer shutdownLog()

	// Create new application with build info
	app := app.NewApp(
		utils.GetEnvWithDefault("APP_NAME", appName),
		utils.GetEnvWithDefault("APP_VERSION", appVersion),
	)
	app.SetOverrides(overrideURL, overrideSecret, overrideTheme)

	// Initialize the application
	if err := app.Initialize(); err != nil {
		log.Fatalf("Failed to initialize application: %v", err)
	}

	// Run the application
	if err := app.Run(); err != nil {
		log.Fatalf("Failed to run application: %v", err)
	}
}
