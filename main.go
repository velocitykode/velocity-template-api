// Command app is a Velocity API: JSON in, JSON out, no pages.
package main

import (
	"context"
	"errors"

	velocity "go.vel.build/velocity"
	"go.vel.build/velocity/config"
)

// main runs the app and exits with its result.
func main() { velocity.Exit(run()) }

// run loads the settings, starts the app and runs the command the arguments
// name, or the web server with none.
func run() (err error) {
	ctx := context.Background()

	// Load the settings from the environment and .env.
	cfg, err := config.Load[Config]()
	if err != nil {
		return err
	}

	// Start the core services; close them when run returns.
	app, err := velocity.New(ctx, cfg)
	if err != nil {
		return err
	}

	defer func() { err = errors.Join(err, app.Close()) }()

	// Add the routes only when the web server starts.
	app.OnServe(func(context.Context) error { return routes(app) })

	return app.Run(ctx)
}
