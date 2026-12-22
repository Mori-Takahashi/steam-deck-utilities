// CryoUtilities
// Copyright (C) 2023 CryoByte33 and contributors to the CryoUtilities project

// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.

// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.

// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package main

import (
	"context"
	"cryoutilities/internal"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/cristalhq/acmd"
)

// firstArg returns the first argument or a helpful error instead of panicking.
func firstArg(args []string) (string, error) {
	if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
		return "", errors.New("missing argument, see 'help'")
	}
	return args[0], nil
}

func main() {
	// Delete old log file
	os.Remove(internal.LogFilePath)
	// Create a log file
	logFile, err := os.OpenFile(internal.LogFilePath, os.O_RDWR|os.O_CREATE, 0666)
	if err != nil {
		log.Panic(err)
	}
	defer logFile.Close()
	log.SetOutput(logFile)

	// Create loggers
	internal.CryoUtils.InfoLog = log.New(logFile, "INFO\t", log.Ldate|log.Ltime)
	internal.CryoUtils.ErrorLog = log.New(logFile, "ERROR\t", log.Ldate|log.Ltime|log.Lshortfile)

	// Print the current version as a test
	internal.CryoUtils.InfoLog.Println("Current Version:", internal.CurrentVersionNumber)

	// Provide a command structure for parsing
	cmds := []acmd.Command{
		{
			Name:        "gui",
			Description: "Run in GUI mode",
			ExecFunc: func(context.Context, []string) error {
				internal.InitUI()
				return nil
			},
		},
		{
			Name:        "swap",
			Description: "Change swap file size in increments of 1GB.",
			ExecFunc: func(_ context.Context, args []string) error {
				internal.CryoUtils.InfoLog.Println("Starting swap file resize...")
				arg, err := firstArg(args)
				if err != nil {
					return err
				}
				size, err := strconv.Atoi(arg)
				if err != nil {
					return err
				}
				err = internal.ChangeSwapSizeCLI(size, false)
				if err != nil {
					return err
				}
				internal.CryoUtils.InfoLog.Println("Success!")
				return nil
			},
		},
		{
			Name:        "swappiness",
			Description: "Change swappiness to the specified value 0-200.",
			ExecFunc: func(_ context.Context, args []string) error {
				internal.CryoUtils.InfoLog.Println("Starting swappiness change...")
				swappiness, err := firstArg(args)
				if err != nil {
					return err
				}
				swappinessInt, convErr := strconv.Atoi(swappiness)
				if convErr != nil || swappinessInt < 0 || swappinessInt > 200 {
					return errors.New("invalid swappiness value")
				}
				err = internal.ChangeSwappiness(swappiness)
				if err != nil {
					return err
				}
				internal.CryoUtils.InfoLog.Println("Success!")
				return nil
			},
		},
		{
			Name:        "hugepages",
			Description: "Enable hugepages or restore the SteamOS default. Accepts 'true', 'false', 'enable' or 'disable'.\n\tRecommended: Enabled (already the SteamOS default)",
			ExecFunc: func(_ context.Context, args []string) error {
				arg, err := firstArg(args)
				if err != nil {
					return err
				}
				arg = strings.ToLower(arg)
				if arg == "true" || arg == "enable" {
					internal.CryoUtils.InfoLog.Println("Enabling HugePages...")
					err := internal.SetHugePages()
					if err != nil {
						return err
					}
				} else if arg == "false" || arg == "disable" {
					internal.CryoUtils.InfoLog.Println("Disabling HugePages...")
					err := internal.RevertHugePages()
					if err != nil {
						return err
					}
				} else {
					return errors.New("invalid argument provided")
				}
				return nil
			},
		},
		{
			Name:        "compaction_proactiveness",
			Description: "EXPERIMENTAL: Set or revert compaction proactiveness. Accepts 'recommended' or 'stock'.",
			ExecFunc: func(_ context.Context, args []string) error {
				arg, err := firstArg(args)
				if err != nil {
					return err
				}
				arg = strings.ToLower(arg)
				if arg == "recommended" {
					internal.CryoUtils.InfoLog.Println("Setting Compaction Proactiveness...")
					err := internal.SetCompactionProactiveness()
					if err != nil {
						return err
					}
				} else if arg == "stock" {
					internal.CryoUtils.InfoLog.Println("Reverting Compaction Proactiveness...")
					err := internal.RevertCompactionProactiveness()
					if err != nil {
						return err
					}
				} else {
					return errors.New("invalid argument provided")
				}
				return nil
			},
		},
		{
			Name:        "defrag",
			Description: "EXPERIMENTAL: Enable or disable hugepage defrag. Accepts 'true', 'false', 'enable' or 'disable'.",
			ExecFunc: func(_ context.Context, args []string) error {
				arg, err := firstArg(args)
				if err != nil {
					return err
				}
				arg = strings.ToLower(arg)
				if arg == "true" || arg == "enable" {
					internal.CryoUtils.InfoLog.Println("Enabling HugePage Defrag...")
					err := internal.RevertDefrag()
					if err != nil {
						return err
					}
				} else if arg == "false" || arg == "disable" {
					internal.CryoUtils.InfoLog.Println("Disabling HugePage Defrag...")
					err := internal.SetDefrag()
					if err != nil {
						return err
					}
				} else {
					return errors.New("invalid argument provided")
				}
				return nil
			},
		},
		{
			Name:        "page_lock_unfairness",
			Description: "EXPERIMENTAL: Set or revert page lock unfairness. Accepts 'recommended' or 'stock'.",
			ExecFunc: func(_ context.Context, args []string) error {
				arg, err := firstArg(args)
				if err != nil {
					return err
				}
				arg = strings.ToLower(arg)
				if arg == "recommended" {
					internal.CryoUtils.InfoLog.Println("Setting Page Lock Unfairness...")
					err := internal.SetPageLockUnfairness()
					if err != nil {
						return err
					}
				} else if arg == "stock" {
					internal.CryoUtils.InfoLog.Println("Reverting Page Lock Unfairness...")
					err := internal.RevertPageLockUnfairness()
					if err != nil {
						return err
					}
				} else {
					return errors.New("invalid argument provided")
				}
				return nil
			},
		},
		{
			Name:        "shmem",
			Description: "Enable shared memory in THP or restore the SteamOS default. Accepts 'true', 'false', 'enable' or 'disable'.\n\tRecommended: Enabled (already the SteamOS default)",
			ExecFunc: func(_ context.Context, args []string) error {
				arg, err := firstArg(args)
				if err != nil {
					return err
				}
				arg = strings.ToLower(arg)
				if arg == "true" || arg == "enable" {
					internal.CryoUtils.InfoLog.Println("Setting Shared Memory...")
					err := internal.SetShMem()
					if err != nil {
						return err
					}
				} else if arg == "false" || arg == "disable" {
					internal.CryoUtils.InfoLog.Println("Reverting Shared Memory...")
					err := internal.RevertShMem()
					if err != nil {
						return err
					}
				} else {
					return errors.New("invalid argument provided")
				}
				return nil
			},
		},
		{
			Name:        "page_cluster",
			Description: "EXPERIMENTAL: zram page-cluster. Accepts 'recommended' (0) or 'stock' (3).",
			ExecFunc: func(_ context.Context, args []string) error {
				arg, err := firstArg(args)
				if err != nil {
					return err
				}
				switch strings.ToLower(arg) {
				case "recommended":
					return internal.SetPageCluster()
				case "stock":
					return internal.RevertPageCluster()
				}
				return errors.New("invalid argument provided")
			},
		},
		{
			Name:        "scheduler",
			Description: "EXPERIMENTAL: sched_ext CPU scheduler (scx_lavd). Accepts 'enable' or 'disable'.",
			ExecFunc: func(_ context.Context, args []string) error {
				arg, err := firstArg(args)
				if err != nil {
					return err
				}
				switch strings.ToLower(arg) {
				case "enable", "true":
					return internal.EnableScxScheduler()
				case "disable", "false":
					return internal.DisableScxScheduler()
				}
				return errors.New("invalid argument provided")
			},
		},
		{
			Name:        "status",
			Description: "Print the current system status (read-only, no sudo needed).",
			ExecFunc: func(context.Context, []string) error {
				fmt.Print(internal.StatusReport())
				return nil
			},
		},
		{
			Name:        "report",
			Description: "Print a diagnostic report for bug reports (status + kernel tweaks, no sudo needed).",
			ExecFunc: func(context.Context, []string) error {
				sizes := internal.GetSteamDataSizes()
				fmt.Print(internal.DiagnosticReport(&sizes))
				return nil
			},
		},
		{
			Name:        "recommended",
			Description: "Apply all non-experimental recommendations (zram-aware swappiness).",
			ExecFunc: func(context.Context, []string) error {
				err := internal.UseRecommendedSettings()
				if err != nil {
					return err
				}
				return nil
			},
		},
		{
			Name:        "stock",
			Description: "Revert everything, including experimental tweaks, to SteamOS defaults.",
			ExecFunc: func(context.Context, []string) error {
				err := internal.UseStockSettings()
				if err != nil {
					return err
				}
				return nil
			},
		},
	}

	// If no args are passed, assume "gui"
	if len(os.Args) <= 1 {
		os.Args = []string{"", "gui"}
	}

	// Basic program metadata
	r := acmd.RunnerOf(cmds, acmd.Config{
		AppName:         "cryoutilities",
		AppDescription:  "CryoByte33's Steam Deck utility script.",
		PostDescription: "NOTE: You NEED to run this with sudo if not using GUI mode.",
		Version:         internal.CurrentVersionNumber,
	})

	// Run the command parser
	if err := r.Run(); err != nil {
		internal.CryoUtils.ErrorLog.Println(err)
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
