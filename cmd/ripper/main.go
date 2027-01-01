package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"time"

	"github.com/Gornak40/algolymp/config"
	"github.com/Gornak40/algolymp/ejudge"
	"github.com/akamensky/argparse"
	"github.com/sirupsen/logrus"
)

const submitVer = "submit"

func main() {
	verdicts := make([]string, 0, len(ejudge.Verdicts)+2)
	for v := range ejudge.Verdicts {
		verdicts = append(verdicts, v)
	}
	verdicts = append(verdicts, submitVer, "results")
	sort.Strings(verdicts)

	parser := argparse.NewParser("ripper", "Submit solutions, read results or change run status (stdin input).")
	cID := parser.Int("i", "cid", &argparse.Options{
		Required: true,
		Help:     "Ejudge contest ID",
	})
	status := parser.Selector("s", "status", verdicts, &argparse.Options{
		Required: true,
		Help:     "submit, results, or a new run status",
	})
	comment := parser.String("c", "comment", &argparse.Options{
		Required: false,
		Help:     "Send run comment",
	})
	pID := parser.Int("p", "pid", &argparse.Options{
		Required: false,
		Help:     "Ejudge problem ID (for submit only)",
	})
	manifest := parser.String("", "problem-yaml", &argparse.Options{
		Help: "Select submit languages from problem.yaml and print JSON lines with run IDs",
	})
	if err := parser.Parse(os.Args); err != nil {
		logrus.WithError(err).Fatal("bad arguments")
	}

	var task *problem
	if *manifest != "" {
		if *status != submitVer || *pID <= 0 {
			logrus.Fatal("--problem-yaml requires -s submit and a positive -p")
		}
		var err error
		task, err = readProblem(*manifest)
		if err != nil {
			logrus.WithError(err).Fatal("cannot read problem.yaml")
		}
	}

	cfg := config.NewConfig()
	ejClient := ejudge.NewEjudge(&cfg.Ejudge)

	sid, err := ejClient.Login()
	if err != nil {
		logrus.WithError(err).Fatal("login failed")
	}

	csid, err := ejClient.MasterLogin(sid, *cID)
	if err != nil {
		logrus.WithError(err).Fatal("master login failed")
	}

	switch *status {
	case "results":
		if err := results(ejClient, csid); err != nil {
			logrus.WithError(err).Fatal("failed to read results")
		}
	case submitVer:
		err = resolveSubmit(ejClient, csid, *pID, task)
	default:
		if err := resolveStatus(ejClient, csid, *status, *comment); err != nil {
			logrus.WithError(err).Fatal("failed to change runs status")
		}
	}

	if err := ejClient.Logout(sid); err != nil {
		logrus.WithError(err).Fatal("logout failed")
	}
	if err != nil {
		logrus.WithError(err).Fatal("failed to submit solutions")
	}
}

func resolveStatus(ejClient *ejudge.Ejudge, csid, status, comment string) error {
	logrus.Info("waiting for run ids input...")
	for {
		var runID int
		_, err := fmt.Scanf("%d", &runID)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		if err := ejClient.ChangeRunStatus(csid, runID, status); err != nil {
			return err
		}
		if comment != "" {
			if err := ejClient.SendRunComment(csid, runID, comment); err != nil {
				return err
			}
		}
	}

	return nil
}

func resolveSubmit(ejClient *ejudge.Ejudge, csid string, pID int, task *problem) error {
	logrus.WithField("pID", pID).Info("waiting for solution names input...")
	encoder := json.NewEncoder(os.Stdout)
	failed := 0
	for {
		var fname string
		_, err := fmt.Scan(&fname)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}

		var run *ejudge.Submission
		if task == nil {
			err = ejClient.SubmitProblem(csid, pID, fname)
		} else {
			var id int
			id, err = task.language(fname)
			if err == nil {
				run, err = ejClient.SubmitRun(csid, pID, fname, id)
			}
		}
		if err != nil {
			logrus.WithError(err).WithField("name", fname).Warn("submission failed")
			failed++
			continue
		}
		if run != nil {
			if err := encoder.Encode(run); err != nil {
				return err
			}
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d submissions failed", failed)
	}

	return nil
}

func results(client *ejudge.Ejudge, sid string) error {
	pending := make(map[int]int)
	for {
		var id int
		if _, err := fmt.Scan(&id); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return err
		}
		pending[id] = 0
	}
	out := json.NewEncoder(os.Stdout)
	deadline := time.Now().Add(3 * time.Minute)
	for len(pending) > 0 {
		last := time.Now().After(deadline)
		for id := range pending {
			run, err := client.RunStatus(sid, id)
			if err != nil {
				pending[id]++
				if last || pending[id] >= 3 {
					logrus.WithField("run", id).Warn("cannot read run status")
					delete(pending, id)
				}
				continue
			}
			pending[id] = 0
			// ejudge runlog.h: 11 is pending, 96-99 are transient.
			if !last && (run.Status >= 96 || run.Status == 11) {
				continue
			}
			if err := out.Encode(run); err != nil {
				return err
			}
			delete(pending, id)
		}
		if len(pending) > 0 {
			time.Sleep(3 * time.Second)
		}
	}
	return nil
}
