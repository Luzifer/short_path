// Prints a shortened but still readable version of the current path
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/Luzifer/rconfig/v2"
	"github.com/sirupsen/logrus"
)

var (
	cfg = struct {
		ExpandedSegments int    `flag:"expanded-segments,e" default:"2" description:"How many segments to keep full-text"`
		LogLevel         string `flag:"log-level" default:"info" description:"Log level (debug, info, warn, error, fatal)"`
		VersionAndExit   bool   `flag:"version" default:"false" description:"Prints current version and exits"`
	}{}

	version = "dev"
)

func initApp() error {
	rconfig.AutoEnv(true)
	if err := rconfig.ParseAndValidate(&cfg); err != nil {
		return fmt.Errorf("parsing cli options: %w", err)
	}

	l, err := logrus.ParseLevel(cfg.LogLevel)
	if err != nil {
		return fmt.Errorf("parsing log-level: %w", err)
	}
	logrus.SetLevel(l)

	return nil
}

func main() {
	var err error
	if err = initApp(); err != nil {
		logrus.WithError(err).Fatal("initializing app")
	}

	if cfg.VersionAndExit {
		logrus.WithField("version", version).Info("short-path")
		os.Exit(0)
	}

	cur, err := os.Getwd()
	if err != nil {
		logrus.WithError(err).Fatal("getting current dir")
	}

	home, err := os.UserHomeDir()
	if err != nil {
		logrus.WithError(err).Fatal("getting home dir")
	}

	cur = strings.Replace(cur, home, "~", 1)

	out := strings.Split(cur, "/")
	for i := 0; i < len(out)-cfg.ExpandedSegments; i++ {
		if len(out[i]) > 0 {
			out[i] = string(out[i][0])
		}
	}

	fmt.Print(strings.Join(out, "/")) //nolint:forbidigo // Intended at this point
}
