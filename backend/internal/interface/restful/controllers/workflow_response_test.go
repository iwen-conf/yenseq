package controllers

import (
	"encoding/json"
	"strings"
	"testing"

	workflowdomain "cloudpsi-backend/internal/domain/workflow"
	"cloudpsi-backend/internal/interface/restful/dto/responses"
)

func TestWorkflowTaskResponseUsesSnakeCaseJSON(t *testing.T) {
	payload := responses.WorkflowTaskListResponse{
		Items: []responses.WorkflowTaskResponse{
			buildWorkflowTaskResponse(workflowdomain.TaskView{
				ID:              "task-1",
				InstanceID:      "inst-1",
				Node:            "review",
				Status:          "pending",
				AssigneeType:    "role_based",
				AssigneeRef:     "store_manager",
				CandidateUserID: "user-1",
			}),
		},
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}
	body := string(raw)
	for _, unexpected := range []string{`"ID"`, `"InstanceID"`, `"CandidateUserID"`} {
		if strings.Contains(body, unexpected) {
			t.Fatalf("response leaked Go field %s: %s", unexpected, body)
		}
	}
	for _, expected := range []string{`"id":"task-1"`, `"instance_id":"inst-1"`, `"candidate_user_id":"user-1"`} {
		if !strings.Contains(body, expected) {
			t.Fatalf("response missing %s: %s", expected, body)
		}
	}
}
