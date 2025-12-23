package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"tui-client/config"
	"tui-client/internal/client"
	"tui-client/internal/tui"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Configuration error: %v\n", err)
		fmt.Fprintln(os.Stderr, "\nRequired environment variables:")
		fmt.Fprintln(os.Stderr, "  AB_BASE_URL      - AccelByte server URL (e.g., https://demo.accelbyte.io)")
		fmt.Fprintln(os.Stderr, "  AB_CLIENT_ID     - OAuth client ID")
		fmt.Fprintln(os.Stderr, "  AB_CLIENT_SECRET - OAuth client secret")
		fmt.Fprintln(os.Stderr, "  SERVICE_URL      - extend-service-extension URL (e.g., http://localhost:8000/guild)")
		fmt.Fprintln(os.Stderr, "\nOptional environment variables:")
		fmt.Fprintln(os.Stderr, "  EVENT_HANDLER_URL - Event handler gRPC URL (default: localhost:6565)")
		os.Exit(1)
	}

	authClient := client.NewAuthClient(cfg.ABBaseURL, cfg.ABClientID, cfg.ABClientSecret, cfg.InsecureSkipTLS)
	serviceClient := client.NewServiceClient(cfg.ServiceURL, cfg.InsecureSkipTLS)
	eventHandlerClient, err := client.NewEventHandlerClient(cfg.EventHandlerURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Could not connect to event handler at %s: %v\n", cfg.EventHandlerURL, err)
		fmt.Fprintln(os.Stderr, "Event handler features will not be available.")
	}
	defer func() {
		if eventHandlerClient != nil {
			eventHandlerClient.Close()
		}
	}()

	app := tui.NewAppModel(authClient, serviceClient, eventHandlerClient, cfg.ABClientID)
	p := tea.NewProgram(app, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running TUI: %v\n", err)
		os.Exit(1)
	}
}
