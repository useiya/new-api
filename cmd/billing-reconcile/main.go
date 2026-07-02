package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
)

func main() {
	var (
		since    int64
		hours    int
		limit    int
		issue    string
		repair   bool
		jsonMode bool
	)
	flag.Int64Var(&since, "since", 0, "scan logs/tasks created or updated after this Unix timestamp")
	flag.IntVar(&hours, "hours", 0, "scan recent N hours; overrides --since when > 0")
	flag.IntVar(&limit, "limit", 200, "maximum issues to return")
	flag.StringVar(&issue, "issue", "", "filter issue type: task_billing_incident, task_failure_missing_refund, task_success_invalid_quota")
	flag.BoolVar(&repair, "repair", false, "apply safe automatic repairs; default is read-only")
	flag.BoolVar(&jsonMode, "json", false, "print JSON output")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: %s [flags]\n\n", os.Args[0])
		fmt.Fprintln(flag.CommandLine.Output(), "Scan task billing reconciliation issues and optionally apply safe repairs.")
		fmt.Fprintln(flag.CommandLine.Output(), "\nFlags:")
		flag.PrintDefaults()
	}
	flag.Parse()
	if common.PrintHelp != nil && *common.PrintHelp {
		flag.Usage()
		return
	}

	common.InitEnv()
	if hours > 0 {
		since = time.Now().Add(-time.Duration(hours) * time.Hour).Unix()
	}

	if err := model.InitDB(); err != nil {
		fmt.Fprintf(os.Stderr, "init db: %v\n", err)
		os.Exit(1)
	}
	if err := model.InitLogDB(); err != nil {
		fmt.Fprintf(os.Stderr, "init log db: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		if err := model.CloseDB(); err != nil {
			fmt.Fprintf(os.Stderr, "close db: %v\n", err)
		}
	}()

	issues, err := service.ScanBillingReconciliationIssues(service.BillingReconciliationOptions{
		Since:     since,
		Limit:     limit,
		IssueType: issue,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "scan: %v\n", err)
		os.Exit(1)
	}

	if !repair {
		printIssues(issues, jsonMode)
		return
	}

	results := make([]service.BillingRepairResult, 0, len(issues))
	ctx := context.Background()
	for _, item := range issues {
		results = append(results, service.RepairBillingReconciliationIssue(ctx, item, service.BillingRepairOptions{}))
	}
	printRepairResults(results, jsonMode)
}

func printIssues(issues []service.BillingReconciliationIssue, jsonMode bool) {
	if jsonMode {
		data, err := common.Marshal(issues)
		if err != nil {
			fmt.Fprintf(os.Stderr, "marshal: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(data))
		return
	}
	fmt.Printf("billing reconciliation issues: %d\n", len(issues))
	for _, item := range issues {
		fmt.Printf("- [%s] %s task=%s db_id=%d user=%d quota=%d repairable=%t reason=%s\n",
			item.Severity, item.Type, item.TaskID, item.TaskDBID, item.UserID, item.Quota, item.Repairable, item.Reason)
	}
}

func printRepairResults(results []service.BillingRepairResult, jsonMode bool) {
	if jsonMode {
		data, err := common.Marshal(results)
		if err != nil {
			fmt.Fprintf(os.Stderr, "marshal: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(data))
		return
	}
	repaired := 0
	for _, item := range results {
		if item.Repaired {
			repaired++
		}
	}
	fmt.Printf("billing reconciliation repairs: %d/%d applied\n", repaired, len(results))
	for _, item := range results {
		status := "skipped"
		if item.Repaired {
			status = "repaired"
		}
		if item.Error != "" {
			status = "error: " + item.Error
		}
		fmt.Printf("- [%s] %s task=%s db_id=%d status=%s\n",
			item.Issue.Severity, item.Issue.Type, item.Issue.TaskID, item.Issue.TaskDBID, status)
	}
}
