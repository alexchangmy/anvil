package tooling

import (
	"context"
	"flag"

	"github.com/alexchangmy/anvil/application"
	"github.com/alexchangmy/anvil/cli"
	"github.com/alexchangmy/anvil/foundation"
	"github.com/alexchangmy/anvil/jobs"
)

// doc-example:begin service-command
type WorkerArguments struct{ Connection string }

var QueueWork = cli.Define("queue:work", "Run the job worker", cli.Flags(func(flags *flag.FlagSet, args *WorkerArguments) {
	flags.StringVar(&args.Connection, "connection", "", "configured job connection")
}, nil)).AllowCheckStart()

func QueueWorkDeclaration(settings application.Settings) (cli.Declaration, error) {
	return QueueWork.Declare(func(foundation.Resolver) (cli.Handler[WorkerArguments], error) {
		return func(ctx context.Context, args WorkerArguments, _ cli.Streams) error {
			if jobs.ConnectionName(args.Connection) != settings.Worker.Connection {
				return cli.Usage("--connection must name the connection of the worker")
			}
			app, err := application.New(settings).Build(ctx)
			if err != nil {
				return err
			}
			return app.Run(ctx, foundation.Worker)
		}, nil
	})
}

// doc-example:end service-command
