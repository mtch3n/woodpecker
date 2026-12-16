// Copyright 2026 Woodpecker Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package bitbucket

import (
	"fmt"
	"strings"
	"time"

	"go.woodpecker-ci.org/woodpecker/v3/server/forge/common"
	"go.woodpecker-ci.org/woodpecker/v3/server/model"
)

func statusName(pipeline *model.Pipeline, workflow *model.Workflow) string {
	return fmt.Sprintf("Woodpecker #%d · %s · %s", pipeline.Number, workflow.Name, statusTrigger(pipeline))
}

func statusTrigger(pipeline *model.Pipeline) string {
	switch {
	case pipeline.IsPullRequest():
		return "pull request from " + pipeline.Branch
	case pipeline.Event == model.EventPush:
		return "push to " + pipeline.Branch
	case pipeline.Event == model.EventTag, pipeline.Event == model.EventRelease:
		return string(pipeline.Event) + " " + strings.TrimPrefix(pipeline.Ref, "refs/tags/")
	case pipeline.Event == model.EventDeploy:
		return "deploy to " + pipeline.DeployTo
	default:
		return string(pipeline.Event)
	}
}

func statusDescription(workflow *model.Workflow) string {
	switch workflow.State {
	case model.StatusSuccess:
		if workflow.Started > 0 && workflow.Finished >= workflow.Started {
			return "Passed in " + (time.Duration(workflow.Finished-workflow.Started) * time.Second).String()
		}
	case model.StatusFailure, model.StatusError:
		if step := failedStep(workflow); step != "" {
			return "Failed at step " + step
		}
	}
	return common.GetPipelineStatusDescription(workflow.State)
}

func failedStep(workflow *model.Workflow) string {
	for _, step := range workflow.Children {
		if (step.State == model.StatusFailure || step.State == model.StatusError) && step.Failure != model.FailureIgnore {
			return step.Name
		}
	}
	return ""
}
