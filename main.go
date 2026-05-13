package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
)

type options struct {
	kg    float64
	cm    float64
	lb    float64
	in    float64
	serve bool
	addr  string
}

func parseFlags(args []string) (options, error) {
	var opts options
	fs := flag.NewFlagSet(`bmi`, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Float64Var(&opts.kg, `kg`, 0, `kilograms`)
	fs.Float64Var(&opts.cm, `cm`, 0, `centimetres`)
	fs.Float64Var(&opts.lb, `lb`, 0, `pounds`)
	fs.Float64Var(&opts.in, `in`, 0, `inches`)
	fs.BoolVar(&opts.serve, `serve`, false, `run HTTP endpoint`)
	fs.StringVar(&opts.addr, `addr`, `127.0.0.1:8080`, `listen address`)
	if err := fs.Parse(args); err != nil {
		return opts, err
	}
	if fs.NArg() > 0 {
		return opts, fmt.Errorf(`unexpected arguments: %v`, fs.Args())
	}
	return opts, nil
}

func measurementFromOptions(opts options) (Measurement, error) {
	metric := opts.kg != 0 || opts.cm != 0
	imperial := opts.lb != 0 || opts.in != 0
	if metric && imperial {
		return Measurement{}, fmt.Errorf(`choose metric or imperial, not both`)
	}
	if metric {
		if opts.kg == 0 || opts.cm == 0 {
			return Measurement{}, fmt.Errorf(`metric input needs --kg and --cm`)
		}
		return ParseMetric(opts.kg, opts.cm)
	}
	if imperial {
		if opts.lb == 0 || opts.in == 0 {
			return Measurement{}, fmt.Errorf(`imperial input needs --lb and --in`)
		}
		return ParseImperial(opts.lb, opts.in)
	}
	return Measurement{}, fmt.Errorf(`provide --kg/--cm or --lb/--in`)
}

func run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseFlags(args)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if opts.serve {
		fmt.Fprintln(stdout, `listening on`, opts.addr)
		if err := http.ListenAndServe(opts.addr, NewBMIHandler()); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	}
	m, err := measurementFromOptions(opts)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	report, err := FormatReport(m)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	fmt.Fprint(stdout, report)
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
