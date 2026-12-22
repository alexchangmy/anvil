package console

import (
	"context"
	"encoding/json"
	"flag"
	"io"
	"log/slog"

	"github.com/alexchangmy/anvil/application"
	"github.com/alexchangmy/anvil/cli"
	"github.com/alexchangmy/anvil/fault"
	"github.com/alexchangmy/anvil/foundation"
	"github.com/alexchangmy/anvil/internal/clidiag"
	"github.com/alexchangmy/anvil/internal/safeerror"
	"github.com/alexchangmy/anvil/jobs"
	jobcommand "github.com/alexchangmy/anvil/jobs/command"
)

type workerArgs struct {
	configArgs
	Connection jobs.ConnectionName
}

func workerFlags() cli.Decoder[workerArgs] {
	return cli.Flags(func(f *flag.FlagSet, a *workerArgs) {
		addConfigurationFlags(f, &a.configArgs)
		f.Func("connection", "required named job connection matching the configured worker", func(name string) error {
			a.Connection = jobs.ConnectionName(name)
			return a.Connection.Validate()
		})
	}, func(a workerArgs) error {
		if a.Connection == "" {
			return clidiag.Usage("--connection is required")
		}
		return nil
	})
}

func (s *session[S]) workQueue(ctx context.Context, a workerArgs, _ cli.Streams) error {
	settings, err := s.loadBackground(a.configArgs, true)
	if err != nil {
		return err
	}
	worker := s.console.app.Framework(&settings).Worker
	if !worker.Enabled || worker.Connection != a.Connection {
		return safeerror.NewFault(fault.Invalid, "queue:work requires an enabled worker selecting --connection")
	}
	settings, err = s.console.kernelSettings(settings, foundation.Worker)
	if err != nil {
		return err
	}
	app, err := s.console.build(ctx, settings)
	if err != nil {
		return err
	}
	return app.Run(ctx, foundation.Worker)
}

func (s *session[S]) schedule(work bool) cli.Handler[configArgs] {
	return func(ctx context.Context, a configArgs, streams cli.Streams) (err error) {
		settings, err := s.loadBackground(a, work)
		if err != nil {
			return err
		}
		if !s.console.app.Framework(&settings).Scheduler.Enabled {
			return safeerror.NewFault(fault.Missing, "schedule command requires scheduler.enabled=true in the framework settings")
		}
		if work {
			settings, err = s.console.kernelSettings(settings, foundation.Scheduler)
			if err != nil {
				return err
			}
		}
		app, err := s.console.build(ctx, settings)
		if err != nil {
			return err
		}
		if work {
			return app.Run(ctx, foundation.Scheduler)
		}
		defer func() { err = safeerror.Join("application shutdown failed", err, app.Shutdown(ctx)) }()
		scheduler, err := app.Resources().Scheduler()
		if err != nil {
			return err
		}
		return json.NewEncoder(streams.Out).Encode(scheduler.Describe())
	}
}

func jobCommand() entry {
	declaration, err := jobcommand.Declaration(func(resolver foundation.Resolver) (*jobs.Connections, error) {
		services, err := application.FromResolver(resolver)
		if err != nil {
			return nil, err
		}
		return services.Jobs, nil
	})
	return entry{name: "jobs", requires: jobsRuntime, declaration: declaration, err: err}
}

func jobConfiguration(args []string, help io.Writer) ([]string, configArgs, error) {
	var settings configArgs
	flags := flag.NewFlagSet("jobs [configuration flags] operation [operation flags]", flag.ContinueOnError)
	flags.SetOutput(help)
	addConfigurationFlags(flags, &settings)
	if err := cli.ParseFlags(flags, args[1:]); err != nil {
		if err == flag.ErrHelp {
			_, err = jobcommand.Parse([]string{"--help"}, help)
		}
		return nil, settings, err
	}
	return append([]string{"jobs"}, flags.Args()...), settings, nil
}

func (s *session[S]) runJobs(ctx context.Context, args configArgs, invocation cli.Invocation, streams cli.Streams) error {
	settings, err := s.loadBackground(args, true)
	if err != nil {
		return err
	}
	builder, err := s.console.app.Compose(settings, application.WithLogger(slog.New(slog.NewJSONHandler(streams.Err, nil))))
	if err != nil {
		return err
	}
	return s.runCLI(ctx, builder, invocation, streams, application.Provider)
}
