package application_common

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/types"
	coolify_sdk "github.com/marconneves/coolify-sdk-go"
	"github.com/marconneves/coolify-sdk-go/application"
	"github.com/marconneves/coolify-sdk-go/deployment"
)

// DefaultDeploymentTimeout is the default of the deployment_timeout attribute.
const DefaultDeploymentTimeout = "15m"

// PollInterval is the delay between two polls of a deployment. Tests lower it.
var PollInterval = 3 * time.Second

// logLines is how many log lines of a failed deployment end up in the error.
const logLines = 20

// Rollout says how a deployment is triggered.
type Rollout int

const (
	// Deploy builds and deploys the application (POST /applications/{uuid}/start).
	Deploy Rollout = iota
	// Restart restarts the application with its current image (POST /applications/{uuid}/restart).
	Restart
)

// DeploymentSettings are the provider-side attributes that control a rollout.
type DeploymentSettings struct {
	Wait    types.Bool
	Timeout types.String
}

// timeout returns the configured deployment timeout, or the default one.
func (s DeploymentSettings) timeout() (time.Duration, error) {
	raw := DefaultDeploymentTimeout
	if !s.Timeout.IsNull() && !s.Timeout.IsUnknown() && s.Timeout.ValueString() != "" {
		raw = s.Timeout.ValueString()
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("invalid deployment_timeout %q", raw)
	}
	return d, nil
}

// Start triggers a deployment of the application and returns the uuid of the
// deployment Coolify queued (empty when it did not return one).
func Start(ctx context.Context, sdk *coolify_sdk.Sdk, applicationUUID string, rollout Rollout) (string, error) {
	if rollout == Restart {
		res, err := sdk.Application.Restart(ctx, applicationUUID)
		if err != nil {
			return "", err
		}
		return res.DeploymentUUID, nil
	}
	res, err := sdk.Application.Start(ctx, applicationUUID, &application.StartOptions{})
	if err != nil {
		return "", err
	}
	return res.DeploymentUUID, nil
}

// Await waits for the deployment when wait_for_deployment is true. It fails
// with the deployment status (and the tail of its logs) when the deployment
// does not end as finished.
func Await(ctx context.Context, sdk *coolify_sdk.Sdk, deploymentUUID string, settings DeploymentSettings) error {
	if !settings.Wait.ValueBool() {
		return nil
	}
	if deploymentUUID == "" {
		return errors.New("coolify did not return a deployment uuid, so the deployment cannot be awaited")
	}
	timeout, err := settings.timeout()
	if err != nil {
		return err
	}
	return WaitForDeployment(ctx, sdk, deploymentUUID, timeout)
}

// WaitForDeployment polls GET /deployments/{uuid} until the deployment reaches
// a final status or the timeout expires.
func WaitForDeployment(ctx context.Context, sdk *coolify_sdk.Sdk, deploymentUUID string, timeout time.Duration) error {
	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	last, err := sdk.Deployment.Wait(waitCtx, deploymentUUID, &deployment.WaitOptions{Interval: PollInterval})
	if err == nil {
		return nil
	}

	var failed *deployment.DeploymentFailedError
	if errors.As(err, &failed) {
		msg := fmt.Sprintf("deployment %s ended with status %q", deploymentUUID, failed.Status)
		if failed.Deployment != nil {
			if tail := logTail(failed.Deployment.Logs); tail != "" {
				msg += ". Last log lines:\n" + tail
			}
		}
		return errors.New(msg)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		status := "unknown"
		if last != nil && last.Status != nil {
			status = *last.Status
		}
		return fmt.Errorf("deployment %s did not finish within %s (last status %q); raise deployment_timeout or check the deployment in Coolify", deploymentUUID, timeout, status)
	}
	return fmt.Errorf("unable to follow deployment %s: %w", deploymentUUID, err)
}

// logTail extracts the last visible lines of the deployment logs, which
// Coolify stores as a JSON array of {output, hidden, ...} entries.
func logTail(logs *string) string {
	if logs == nil || *logs == "" {
		return ""
	}
	var entries []struct {
		Output string `json:"output"`
		Hidden bool   `json:"hidden"`
	}
	if err := json.Unmarshal([]byte(*logs), &entries); err != nil {
		return ""
	}
	lines := []string{}
	for _, e := range entries {
		if e.Hidden || strings.TrimSpace(e.Output) == "" {
			continue
		}
		lines = append(lines, strings.TrimRight(e.Output, "\n"))
	}
	if len(lines) > logLines {
		lines = lines[len(lines)-logLines:]
	}
	return strings.Join(lines, "\n")
}
