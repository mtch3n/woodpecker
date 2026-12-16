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
	"testing"

	"github.com/stretchr/testify/assert"

	"go.woodpecker-ci.org/woodpecker/v3/server/model"
)

func TestStatusName(t *testing.T) {
	workflow := &model.Workflow{Name: "ci"}
	tests := []struct {
		pipeline *model.Pipeline
		want     string
	}{
		{&model.Pipeline{Number: 128, Event: model.EventPush, Branch: "dev"}, "Woodpecker #128 · ci · push to dev"},
		{&model.Pipeline{Number: 7, Event: model.EventPull, Branch: "feat/x"}, "Woodpecker #7 · ci · pull request from feat/x"},
		{&model.Pipeline{Number: 9, Event: model.EventTag, Ref: "refs/tags/v1.2.0"}, "Woodpecker #9 · ci · tag v1.2.0"},
		{&model.Pipeline{Number: 3, Event: model.EventDeploy, DeployTo: "staging"}, "Woodpecker #3 · ci · deploy to staging"},
		{&model.Pipeline{Number: 4, Event: model.EventManual}, "Woodpecker #4 · ci · manual"},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, statusName(tt.pipeline, workflow))
	}
}

func TestStatusDescription(t *testing.T) {
	assert.Equal(t, "Passed in 3m12s", statusDescription(&model.Workflow{State: model.StatusSuccess, Started: 100, Finished: 292}))
	assert.Equal(t, "Pipeline was successful", statusDescription(&model.Workflow{State: model.StatusSuccess}))
	assert.Equal(t, "Pipeline is running", statusDescription(&model.Workflow{State: model.StatusRunning}))

	failed := &model.Workflow{State: model.StatusFailure, Children: []*model.Step{
		{Name: "install", State: model.StatusSuccess},
		{Name: "lint", State: model.StatusFailure, Failure: model.FailureIgnore},
		{Name: "test", State: model.StatusFailure, Failure: model.FailureFail},
		{Name: "build", State: model.StatusSkipped},
	}}
	assert.Equal(t, "Failed at step test", statusDescription(failed))
	assert.Equal(t, "Pipeline failed", statusDescription(&model.Workflow{State: model.StatusFailure}))
}
